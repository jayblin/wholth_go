package wholth

// #ifndef WHOLTH_GO_INIT
// #include "wholth/wholth.h"
// #endif
import "C"
import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"unsafe"
	"wholth_go/cache"
	"wholth_go/container"
	"wholth_go/logger"
	"wholth_go/util"
)

/** @deprecated move to routes when ready */
const ROUTE_FOOD_LIST = "/food"

/** @deprecated move to routes when ready */
const FORM_FOOD_LIST = "food-search-form"

const CACHE_FOOD = "g_cache_food"

type Food struct {
	Id              string
	Title           string
	PrepTime        string
	TopNutrient     string
	CalibratedMass  string
	IngredientsMass string

	// non datababse fields
	GroupId string
}

func (f Food) EntityAlias() string {
	return "food"
}

type FoodPage struct {
	Page
}

func FoodPageNew(perPage uint64) (FoodPage, error) {
	var handle *C.wholth_Page = nil

	werr := C.wholth_pages_food(&handle, C.uint64_t(perPage))
	var err error = nil

	if !C.wholth_error_ok(&werr) {
		err = errors.New(toStr(werr.message))
	}

	werr = C.wholth_pages_food_locale_id(handle, toStrView(DEFAULT_LOCALE_ID))
	if !C.wholth_error_ok(&werr) {
		err = errors.New(toStr(werr.message))
	}

	return FoodPage{Page{handle}}, err
}

func (t *FoodPage) SetTitle(title string) {
	C.wholth_pages_food_title(t.Handle, toStrView(title))
}

// func (t *FoodPage) SetIngredients(titles string) {
// 	C.wholth_pages_food_ingredients(t.Handle, toStrView(titles))
// }

func (t *FoodPage) SetId(id string) {
	C.wholth_pages_food_id(t.Handle, toStrView(id))
}

func (t *FoodPage) At(i uint64) Food {
	ptr := &C.wholth_Food{}

	err := C.wholth_pages_at(
		t.Handle,
		(unsafe.Pointer)(ptr),
		C.uint64_t(i))

	if !C.wholth_error_ok(&err) {
		return Food{}
	}

	val := *ptr

	result := Food{
		Id:              toStr(val.id),
		Title:           toStr(val.title),
		PrepTime:        toStr(val.preparation_time),
		TopNutrient:     toStr(val.top_nutrient),
		IngredientsMass: toStr(val.ingredients_mass_g),
	}

	cache.Set(CACHE_FOOD, result.Id, result)

	return result
}

type FindGroupedFoodsByTokenArgs struct {
	Request *http.Request
	Tokens  []string
	GroupId string
}

type FindFoodQuery struct {
	util.QueryPagination
	Tokens  []string
	Id      string
	GroupId string
	Request *http.Request
}

func FindFoods(q FindFoodQuery) (util.PaginatableList[Food], error, logger.Severity) {
	list := util.PaginatableList[Food]{}

	binds := make([]Bindable, 5)

	combinedTokens := ""

	strings.Join(q.Tokens, " ")
	for _, title := range q.Tokens {
		var cnt = strings.Count(title, " ")
		cnt += strings.Count(title, "\r")
		cnt += strings.Count(title, "\n")

		if cnt == len(title) {
			continue
		}

		trimmed := strings.Trim(title, " \n\r")

		combinedTokens += trimmed + "* "
	}

	res, err, sev := ExecStmtResultNew()
	defer res.ContainedDelete(container.Instance(q.Request))

	// limit
	binds[0].Value = strconv.FormatUint(q.Limit, 10)
	// page
	binds[1].Value = strconv.FormatUint(q.PageNumber, 10)
	// locale
	binds[2].Value = DEFAULT_LOCALE_ID
	// title
	if "" == combinedTokens {
		binds[3].IsNull = true
	} else {
		binds[3].Value = "{title}:(" + combinedTokens + ")"
	}
	// id
	if "" == q.Id {
		binds[4].IsNull = true
	} else {
		binds[4].Value = q.Id
	}

	err, sev = res.Bind2(binds)

	if nil != err {
		return list, err, sev
	}

	err, sev = res.Fetch("food_select.sql")

	if nil != err {
		return list, err, sev
	}

	sz := res.RowCount()

	if 0 == sz {
		return list, nil, logger.DEBUG
	}

	cnt, _ := strconv.ParseUint(res.At(0, 0), 10, 64)
	list.Pagination.PageCurrent = q.PageNumber + 1
	list.Pagination.Count = cnt
	list.Pagination.PageMax = uint64(math.Ceil(float64(cnt) / float64(q.Limit)))
	list.Values = make([]Food, sz-1)
	list.Q = strings.Join(q.Tokens, " ")

	for i := range sz - 1 {
		j := uint(i + 1)
		item := Food{
			Id:              res.At(j, 0),
			Title:           res.At(j, 1),
			PrepTime:        res.At(j, 2),
			TopNutrient:     res.At(j, 3),
			IngredientsMass: res.At(j, 4),
			CalibratedMass:  res.At(j, 5),
			GroupId:         q.GroupId,
		}
		list.Values[i] = item

		cache.Set(CACHE_FOOD, item.Id, item)
	}

	return list, nil, logger.NOTICE
}
