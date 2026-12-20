package food

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	// "net/url"
	"strconv"

	// "net/url"
	// "slices"
	// "strings"
	// "wholth_go/cache"
	"wholth_go/logger"
	"wholth_go/route"
	"wholth_go/route/ingredient"
	"wholth_go/route/nutrient"
	"wholth_go/util"
	"wholth_go/wholth"
)

type ListFoodsPage struct {
	route.HtmlPage
	util.SearchForm
	util.PaginatableList[wholth.Food]
	PostForm wholth.PostFoodsForm
}

func HttpGetFood(w http.ResponseWriter, r *http.Request) {
	var limit, limit_err = strconv.Atoi(r.URL.Query().Get("limit"))

	if nil != limit_err || limit < 0 {
		limit = 20
	} else if limit > 50 {
		limit = 50
	}

	query := wholth.FindFoodQuery{
		QueryPagination: util.PaginationExtractFromUrl(r),
	}

	q := r.URL.Query()
	food_q := q.Get("q")

	if "" != food_q {
		query.Tokens = strings.SplitN(food_q, " ", 10)
	}

	// TODO ALERT
	list, _, _ := wholth.FindFoods(query)

	page := ListFoodsPage{}
	page.Q = food_q
	page.PaginatableList = list

	page.SearchForm.Id = wholth.FORM_FOOD_LIST
	page.SearchForm.Action = wholth.ROUTE_FOOD_LIST

	if "" != q.Get("as_radio") {
		route.RenderHtmlTemplates(
			w,
			r,
			page,
			"templates/food/get/as_subdoc/index.html",

			"templates/utils/search.html",
			"templates/utils/paginator.html",

			"templates/food/get/as_subdoc/content.html",
			"templates/food/get/as_radio/suggestion.html",
		)
	} else if "" != q.Get("as_subdoc") {
		route.RenderHtmlTemplates(
			w,
			r,
			page,
			"templates/food/get/as_subdoc/index.html",

			"templates/utils/search.html",
			"templates/utils/paginator.html",

			"templates/food/get/as_subdoc/content.html",
			"templates/food/get/suggestion.html",
		)
	} else {
		page.HtmlPage = route.DefaultHtmlPage(r)
		page.PostForm = wholth.PostFoodsFormDefault()
		page.Meta.Title = "Пища"
		page.Meta.Description = "Список/добавление/изменение пищи."

		route.RenderHtmlTemplates(
			w,
			r,
			page,
			"templates/index.html",

			"templates/utils/search.html",
			"templates/utils/paginator.html",

			"templates/food/get/content.html",
			"templates/food/get/suggestion.html",
			// "templates/food/post/form.html",

			"templates/ingredient/list_item.html",
			"templates/nutrient/list_item.html",
		)
	}
}

func findRecipeStep(foodId string) wholth.RecipeStep {
	result := wholth.RecipeStep{}

	var wpage, wpageErr = wholth.RecipeStepNew()

	defer wpage.Close()

	if nil != wpageErr {
		return result
	}

	wpage.SetId(foodId)

	wpage.Fetch()

	size := wpage.Size()

	if 0 == size {
		// w.WriteHeader(http.StatusNotFound)
		return result
	}

	return wpage.Get()
}

// todo add pagination
// todo query
func findIngredients(foodId string) util.PaginatableList[wholth.Ingredient] {
	var wpage, wpageErr = wholth.IngredientPageNew(50)

	defer wpage.Close()

	result := util.PaginatableList[wholth.Ingredient]{}

	if nil != wpageErr {
		result.Values = make([]wholth.Ingredient, 0)
		return result
	}

	wpage.SetFoodId(foodId)

	wpage.Fetch()

	size := wpage.Size()

	result.Values = make([]wholth.Ingredient, size)
	result.Pagination = wpage.Pagination()

	for i := range size {
		result.Values[i] = wpage.At(i)
	}

	return result
}

// todo add pagination
// todo query
func findFoodNutrients(foodId string) util.PaginatableList[wholth.FoodNutrient] {
	var wpage, wpageErr = wholth.FoodNutrientPageNew(100)

	defer wpage.Close()

	result := util.PaginatableList[wholth.FoodNutrient]{}

	if nil != wpageErr {
		result.Values = make([]wholth.FoodNutrient, 0)
		return result
	}

	wpage.SetFoodId(foodId)

	wpage.Fetch()

	size := wpage.Size()

	result.Values = make([]wholth.FoodNutrient, size)
	result.Pagination = wpage.Pagination()

	for i := range size {
		nut := wpage.At(i)
		nut.Checked = false
		result.Values[i] = nut
	}

	return result
}

func fetchPostFoodsFormFromDb(foodId string) (wholth.PostFoodsForm, int) {
	form := wholth.PostFoodsFormDefault()

	list, err, _ := wholth.FindFoods(wholth.FindFoodQuery{
		QueryPagination: util.QueryPagination{Limit: 1, PageNumber: 0},
		Id:              foodId,
	})

	if nil != err || 0 == len(list.Values) {
		return form, http.StatusNotFound
	}

	food := list.Values[0]

	form.Food = food
	form.RecipeStep = findRecipeStep(food.Id)
	form.Ingredients.PaginatableList = findIngredients(food.Id)
	form.Nutrients.PaginatableList = findFoodNutrients(food.Id)

	return form, http.StatusOK
}

func HttpGetFoodId(w http.ResponseWriter, r *http.Request) {
	foodId := r.PathValue("id")
	form, status := fetchPostFoodsFormFromDb(foodId)

	if http.StatusOK != status {
		w.WriteHeader(status)
		return
	}

	page := ListFoodsPage{
		HtmlPage: route.DefaultHtmlPage(r),
		PostForm: form,
	}
	page.Meta.Title = form.Food.Title
	// page.Meta.Description = "Форма алол прикол карбидол"

	route.RenderHtmlTemplates(
		w,
		r,
		page,
		"templates/index.html",

		"templates/utils/search.html",
		"templates/utils/paginator.html",

		"templates/food/_id/get/content.html",
		"templates/food/post/form.html",

		"templates/ingredient/list_item.html",
		"templates/nutrient/list_item.html",
	)
}

func populateTopNutrients(form *wholth.PostFoodsForm) {
	result, err, _ := wholth.ExecStmtResultNew()
	defer result.Delete()

	if nil != err {
		logger.Error("populateTopNutrients_STMT_RES_INIT: " + err.Error())
		return
	}

	err, _ = result.Bind(wholth.DEFAULT_LOCALE_ID)

	if nil != err {
		logger.Error("populateTopNutrients_STMT_RES_BIND: " + err.Error())
		return
	}

	err, _ = result.Fetch("nutrient_top_select.sql")

	if nil != err {
		logger.Error("populateTopNutrients_STMT_RES_FETCH: " + err.Error())
		return
	}

	sz := result.RowCount()

	if sz == 0 {
		return
	}

	form.Nutrients.Count = sz
	form.Nutrients.PageCurrent = 0
	form.Nutrients.PageMax = 0
	form.Nutrients.Values = make([]wholth.FoodNutrient, sz)
	for i := range uint(sz) {
		form.Nutrients.Values[i] = wholth.FoodNutrient{
			Nutrient: wholth.Nutrient{
				Id:    result.At(i, 0),
				Title: result.At(i, 1),
				Unit:  result.At(i, 2),
			},
			Checked: false,
		}
	}
}

func renderRecipeForm(w http.ResponseWriter, r *http.Request, page *ListFoodsPage) {
	route.RenderHtmlTemplates(
		w,
		r,
		page,
		"templates/index.html",

		"templates/utils/search.html",
		"templates/utils/paginator.html",

		"templates/food/_id/get/content.html",
		"templates/food/post/form.html",

		"templates/ingredient/list_item.html",
		"templates/nutrient/list_item.html",
	)
}

func HttpGetRecipeAdd(w http.ResponseWriter, r *http.Request) {
	form := wholth.PostFoodsFormDefault()

	populateTopNutrients(&form)

	page := ListFoodsPage{
		HtmlPage: route.DefaultHtmlPage(r),
		PostForm: form,
	}
	page.Meta.Title = form.Food.Title

	renderRecipeForm(w, r, &page)
}

func HttpGetRecipeIdCopy(w http.ResponseWriter, r *http.Request) {
	foodId := r.PathValue("id")
	form, status := fetchPostFoodsFormFromDb(foodId)

	if http.StatusOK != status {
		w.WriteHeader(status)
		return
	}

	for i, _ := range form.Ingredients.Values {
		form.Ingredients.Values[i].Checked = true
		form.Ingredients.Values[i].Id = ""
	}

	for i, _ := range form.Nutrients.Values {
		form.Nutrients.Values[i].Checked = true
	}

	form.Target = "_self"
	form.Action = fmt.Sprintf("/recipe/%s/copy", form.Food.Id)
	form.Food.Title = fmt.Sprintf(
		"%s - %d",
		form.Food.Title,
		time.Now().Unix(),
	)
	form.Food.Id = ""

	page := ListFoodsPage{
		HtmlPage: route.DefaultHtmlPage(r),
		PostForm: form,
	}
	page.Meta.Title = "Копируем рецепт"

	renderRecipeForm(w, r, &page)
}

type PagePostFoods struct {
	route.HtmlPage
	PostForm wholth.PostFoodsForm
}

func PagePostFoodsDefault() PagePostFoods {
	result := PagePostFoods{}

	result.PostForm = wholth.PostFoodsFormDefault()

	return result
}

func postFoodsFormFromRequest(r *http.Request) wholth.PostFoodsForm {
	r.ParseForm()
	result := wholth.PostFoodsFormDefault()
	result.Food = wholth.Food{
		Id:    r.PostForm.Get("food_id"),
		Title: r.PostForm.Get("food_title"),
	}
	result.RecipeStep = wholth.RecipeStep{
		Id:          r.PostForm.Get("recipe_step_id"),
		Time:        r.PostForm.Get("recipe_step_time"),
		Description: r.PostForm.Get("recipe_step_description"),
	}
	result.Ingredients.Values = ingredient.IngredientsFromRequest(r.PostForm)
	result.Nutrients.Values = nutrient.FoodNutrientsFromRequest(r.PostForm)

	result.CalibratedMass = r.PostForm.Get("calibrated_mass")

	return result
}

func postDaFood(r *http.Request) *PagePostFoods {
	page := PagePostFoodsDefault()
	page.HtmlPage = route.DefaultHtmlPage(r)
	page.PostForm = postFoodsFormFromRequest(r)

	status, err := wholth.SaveFood(&page.PostForm)

	if nil != err {
		page.PostForm.Status.Alias = status
		page.PostForm.Status.Message = err.Error()
	} else {
		formEnriched, _ := fetchPostFoodsFormFromDb(page.PostForm.Food.Id)

		formEnriched.Status.Alias = status
		formEnriched.Status.Message = "Успешно сохранено!"

		page.PostForm = formEnriched
	}

	return &page
}

func HttpPostFood(w http.ResponseWriter, r *http.Request) {
	page := postDaFood(r)

	route.RenderHtmlTemplates(
		w,
		r,
		page,
		"templates/food/post/form.html",

		"templates/utils/search.html",
		"templates/utils/paginator.html",

		"templates/ingredient/list_item.html",
		"templates/nutrient/list_item.html",
	)
}

func HtpPostRecipeIdCopy(w http.ResponseWriter, r *http.Request) {
	postPage := postDaFood(r)

	w.Header().Add("Location", fmt.Sprintf("/food/%s", postPage.PostForm.Food.Id))
	w.WriteHeader(http.StatusSeeOther)
}
