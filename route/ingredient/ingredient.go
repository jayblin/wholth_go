package ingredient

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"wholth_go/cache"
	"wholth_go/container"
	"wholth_go/logger"
	"wholth_go/route"
	"wholth_go/util"

	// "wholth_go/util"
	"wholth_go/wholth"
)

func ingredientsFromRequestV1(query url.Values) []wholth.Ingredient {
	var values []wholth.Ingredient

	food_ids, ing_ok := query["ingredient"]
	if !ing_ok || len(food_ids) <= 0 {
		return values
	}

	for _, food_id := range food_ids {

		ingredient_id := query[fmt.Sprintf("ingredient_%s_id", food_id)]
		ingredient_mass := query[fmt.Sprintf("ingredient_%s_mass", food_id)]

		if len(ingredient_mass) != 1 {
			continue
		}

		var id = ""
		if len(ingredient_id) == 1 {
			id = ingredient_id[0]
		}

		mass := ingredient_mass[0]

		ing := wholth.Ingredient{
			Id:            id,
			FoodId:        food_id,
			Title:         food_id,
			TopNutrient:   "",
			PrepTime:      "",
			CanonicalMass: mass,
			Checked:       true,
		}

		cached, ok := cache.Get(wholth.CACHE_FOOD, food_id)

		if ok && nil != cached {
			food := cached.(wholth.Food)
			ing.Title = food.Title
			ing.TopNutrient = food.TopNutrient
			ing.PrepTime = food.PrepTime
			ing.IngredientsMass = food.IngredientsMass
		}

		values = append(values, ing)
		continue
	}

	return values
}

func ingredientsFromRequestV2(query url.Values) []wholth.Ingredient {
	var values []wholth.Ingredient

	groups, groups_ok := query["ingredient_group"]

	if !groups_ok || len(groups) <= 0 {
		return values
	}

	for _, group_id := range groups {

		food_ids := query[fmt.Sprintf("ingredient_group_%s_food_id", group_id)]

		var food_id = ""
		if len(food_ids) != 1 {
			continue
		}

		ingredient_masses := query[fmt.Sprintf("ingredient_group_%s_mass", group_id)]

		if len(ingredient_masses) != 1 {
			continue
		}

		food_id = food_ids[0]
		mass := ingredient_masses[0]

		ing := wholth.Ingredient{
			Id:            "",
			FoodId:        food_id,
			Title:         "",
			TopNutrient:   "",
			PrepTime:      "",
			CanonicalMass: mass,
			Checked:       true,
		}

		cached, ok := cache.Get(wholth.CACHE_FOOD, food_id)

		if ok && nil != cached {
			food := cached.(wholth.Food)
			ing.Title = food.Title
			ing.TopNutrient = food.TopNutrient
			ing.PrepTime = food.PrepTime
			ing.IngredientsMass = food.IngredientsMass
		}

		values = append(values, ing)
		continue
	}

	return values
}

func IngredientsFromRequest(query url.Values) []wholth.Ingredient {
	list_v1 := ingredientsFromRequestV1(query)
	list_v2 := ingredientsFromRequestV2(query)

	if 0 == len(list_v1) {
		return list_v2
	} else if 0 == len(list_v2) {
		return list_v1
	}

	result := make(
		[]wholth.Ingredient,
		int(math.Max(float64(len(list_v1)), float64(len(list_v2)))),
	)

	for _, i := range list_v1 {
		result = append(result, i)
		var found = wholth.Ingredient{Id: ""}
		for _, j := range list_v2 {
			if j.FoodId == i.FoodId {
				found = i
				break
			}
		}
		if "" != found.Id {
			result = append(result, found)
		}
	}

	return result
}

type FoodWithGroupId struct {
	wholth.Food
	GroupId string
}

type ListIngredientsPage struct {
	route.HtmlPage
	util.SearchForm
	util.PaginatableList[wholth.Ingredient]
}

// Deprecated: use HttpPostIngredientMultiGet.
func HttpGetIngredient(w http.ResponseWriter, r *http.Request) {
	// sess, _ := session.Get(r)
	query := r.URL.Query()
	titles_raw := util.ModifyQueryForSearch(query.Get("q"))
	result_container_id := query.Get("result_container_id")

	if "" == result_container_id {
		result_container_id = wholth.FORM_INGREDIENT_LIST
	}

	if "" == titles_raw {
		util.TextResponse(w, http.StatusBadRequest, "Не передано ни одно название!")
		return
	}

	page, pageErr := wholth.FoodPageNew(50)

	defer page.Close()

	if nil != pageErr {
		logger.Alert(pageErr.Error())
		w.Write([]byte(pageErr.Error()))
		return
	}

	var values = IngredientsFromRequest(query)

	page.SetTitle(titles_raw)

	page_number, page_number_err := strconv.Atoi(query.Get("page_number"))

	if nil == page_number_err && (page_number-1) >= 0 {
		page.SkipTo(page_number - 1)
	}

	page.Fetch()

	size := page.Size()

	for j := range size {
		food := page.At(j)

		k := slices.IndexFunc(values, func(f wholth.Ingredient) bool {
			return f.FoodId == food.Id
		})

		if -1 != k {
			continue
		}

		values = append(values, wholth.Ingredient{
			Id:              "",
			FoodId:          food.Id,
			Title:           food.Title,
			TopNutrient:     food.TopNutrient,
			PrepTime:        food.PrepTime,
			IngredientsMass: food.IngredientsMass,
			CanonicalMass:   "",
		})
	}

	htmlPage := ListIngredientsPage{
		HtmlPage: route.DefaultHtmlPage(r),
		PaginatableList: util.PaginatableList[wholth.Ingredient]{
			Values:     values,
			Pagination: page.Pagination(),
			Q:          titles_raw,
		},
		SearchForm: util.SearchForm{
			Action: wholth.ROUTE_INGREDIENT_LIST,
			Id:     result_container_id,
		},
	}
	// htmlPage.Meta.Title = "d"

	var suggestion_template = "templates/ingredient/get/suggestion/default.html"

	group_id := query.Get("as_grouped")
	if "" != group_id {
		suggestion_template = "templates/ingredient/get/suggestion/as_grouped.html"

		for i,_ := range htmlPage.Values {
			htmlPage.Values[i].GroupId = group_id
		}
	}

	route.RenderHtmlTemplates(
		w,
		r,
		htmlPage,
		"templates/ingredient/index.html",

		"templates/utils/search.html",
		"templates/utils/paginator.html",

		"templates/ingredient/suggestion_list.html",
		suggestion_template,
	)
}

func getIngredients(r *http.Request, tokens []string, group_id string) (
	util.PaginatableList[FoodWithGroupId], error, logger.Severity) {

	list := util.PaginatableList[FoodWithGroupId]{}
	pagination := util.QueryPaginationExtract(r.URL)

	binds := make([]wholth.Bindable, 4)

	combinedTokens := ""

	strings.Join(tokens, " ")
	for _, title := range tokens {
		var cnt = strings.Count(title, " ")
		cnt += strings.Count(title, "\r")
		cnt += strings.Count(title, "\n")

		if cnt == len(title) {
			continue
		}

		trimmed := strings.Trim(title, " \n\r")

		combinedTokens += trimmed + "* "
	}

	if "" == combinedTokens {
		return list, errors.New("NO_TOKENS"), logger.NOTICE
	}

	res, err, sev := wholth.ExecStmtResultNew()
	defer res.ContainedDelete(container.Instance(r))

	// limit
	binds[0].Value = "10"
	// page
	binds[1].Value = strconv.FormatUint(pagination.PageNumber, 10)
	// locale
	binds[2].Value = wholth.DEFAULT_LOCALE_ID
	// title
	binds[3].Value = "{title}:(" + combinedTokens + ")"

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
	list.Pagination.PageCurrent = 1
	list.Pagination.Count = cnt
	list.Pagination.PageMax = uint64(math.Ceil(float64(cnt) / float64(pagination.Limit)))
	list.Values = make([]FoodWithGroupId, sz-1)
	list.Q = strings.Join(tokens, " ")

	for i := range sz - 1 {
		j := uint(i + 1)
		item := FoodWithGroupId{}
		item.Food = wholth.Food{
			Id:              res.At(j, 0),
			Title:           res.At(j, 1),
			PrepTime:        res.At(j, 2),
			TopNutrient:     res.At(j, 3),
			IngredientsMass: res.At(j, 4),
		}
		item.GroupId = group_id
		list.Values[i] = item

		cache.Set(wholth.CACHE_FOOD, item.Food.Id, item.Food)
	}

	return list, err, sev
}

func HttpPostIngredientMultiGet(w http.ResponseWriter, r *http.Request) {
	// query := r.URL.Query()
	// text := query.Get("ingredient_text_list")
	text := r.PostFormValue("ingredient_text_list")

	type MapElement struct {
		util.PaginatableList[FoodWithGroupId]
		util.SearchForm
		Mass  uint64
		Error error
	}

	type ResultPage struct {
		route.HtmlPage
		Lines  []string
		Values []MapElement
		// Map map[string]MapElement
	}

	// result := make(map[string]MapElement)
	lines := make([]string, 0)
	result := make([]MapElement, 0)

	var i = uint64(0)
	for line := range strings.Lines(text) {
		i++

		if 0 == len(line) {
			continue
		}

		tokens := strings.SplitN(line, " ", 10)

		if 0 == len(tokens) {
			continue
		}

		// if "" == strings.Trim(tokens[len(tokens)-1], " \r\n") {
		// 	continue
		// }

		var mass = uint64(0)

		if len(tokens) > 1 {
			raw := strings.Trim(tokens[len(tokens)-1], " \r\n")
			mass, _ = strconv.ParseUint(raw, 10, 64)

			tokens = tokens[:len(tokens)-1]
		}

		list, err, _ := getIngredients(r, tokens, strconv.FormatUint(i-1, 10))

		if nil != err && err.Error() == "NO_TOKENS" {
			continue
		}

		element := MapElement{
			PaginatableList: list,
			Mass:            mass,
			Error:           err,
		}
		element.SearchForm.Id = fmt.Sprintf("ingredient-search-sub-%d", i)
		element.SearchForm.Action = "/ingredient"
		// result[line] = element
		lines = append(lines, line)
		result = append(result, element)
	}

	htmlPage := ResultPage{
		HtmlPage: route.DefaultHtmlPage(r),
		// Map: result,
		Lines:  lines,
		Values: result,
	}
	route.RenderHtmlTemplates(
		w,
		r,
		htmlPage,
		"templates/ingredient/post/multi_get.html",

		"templates/ingredient/get/suggestion/as_grouped.html",

		"templates/utils/search.html",
		"templates/utils/paginator.html",
		//
		// "templates/ingredient/suggestion.html",
		// "templates/ingredient/list_item.html",
	)
}
