package ingredient

import (
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"wholth_go/cache"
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

		for i, _ := range htmlPage.Values {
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

func HttpPostIngredientMultiGet(w http.ResponseWriter, r *http.Request) {
	var root_template = "templates/ingredient/post/multi_get.html"
	var text = r.PostFormValue("ingredient_text_list")

	if "" == text {
		root_template = "templates/ingredient/post/multi_get_q.html"
		text = r.PostFormValue("q")
	}

	type MapElement struct {
		util.PaginatableList[wholth.Food]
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

		if "" == strings.Trim(tokens[len(tokens)-1], " \r\n") {
			continue
		}

		var mass = uint64(0)

		if len(tokens) > 1 {
			raw := strings.Trim(tokens[len(tokens)-1], " \r\n")
			mass, _ = strconv.ParseUint(raw, 10, 64)

			tokens = tokens[:len(tokens)-1]
		}

		if len(tokens) == 0 {
			continue
		}

		list, err, _ := wholth.FindFoods(wholth.FindFoodQuery{
			QueryPagination: util.PaginationExtractFromPostForm(r),
			Tokens:          tokens,
			GroupId:         strconv.FormatUint(i-1, 10),
		})

		element := MapElement{
			PaginatableList: list,
			Mass:            mass,
			Error:           err,
		}
		element.SearchForm.Id = fmt.Sprintf("ingredient-search-sub-%d", i)
		element.SearchForm.Action = "/ingredient/multi-get"
		element.SearchForm.Method = "POST"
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
		root_template,

		"templates/ingredient/get/suggestion/as_grouped.html",

		"templates/utils/search.html",
		"templates/utils/paginator.html",
		//
		// "templates/ingredient/suggestion.html",
		// "templates/ingredient/list_item.html",
	)
}
