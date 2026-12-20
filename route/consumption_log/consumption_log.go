package consumption_log

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	// "wholth_go/logger"
	"wholth_go/logger"
	"wholth_go/route"
	"wholth_go/session"
	"wholth_go/util"
	"wholth_go/wholth"
)

const GROUP_ID_MAIN = "main"

type MapElement struct {
	NutrientAmountSum struct {
		Calories      float64
		Proteins      float64
		Fats          float64
		Carbohydrates float64
	}
	Values []wholth.ConsumptionLog
}

type ListConsumptionLogsPage struct {
	route.HtmlPage
	util.Pagination
	util.SearchForm
	util.Status
	Groups       []string
	Map          map[string]MapElement
	Q            string
	PostForms    []wholth.ConsumptionLogPostForm
	ConsumedFrom wholth.DateTime
	ConsumedTo   wholth.DateTime
	GroupId      string
}

func HttpGetConsumptionLog(w http.ResponseWriter, r *http.Request) {
	page, pageErr := wholth.ConsumptionLogPageNew(50)

	defer page.Close()

	if nil != pageErr {
		logger.Alert(pageErr.Error())
		w.Write([]byte(pageErr.Error()))
		return
	}

	sess_v := r.Context().Value(session.SessionKey)
	sess := sess_v.(session.HttpSession)
	page.SetUserId(sess.UserId)

	now := time.Now()

	q := r.URL.Query()
	from := wholth.DateTimeCreate(q.Get("consumed_from_date"), q.Get("consumed_from_time"))
	_, fromErr := from.ToTime()
	if nil != fromErr {
		// TODO adapt to user's timezone
		// from = time.Now().Add(time.Hour * 5).Add(-48 * time.Hour)
		from.UpdateFromTime(now.Add(time.Hour * -48).Truncate(24 * time.Hour))
	}

	to := wholth.DateTimeCreate(q.Get("consumed_to_date"), q.Get("consumed_to_time"))
	_, toErr := to.ToTime()
	if nil != toErr {
		// TODO adapt to user's timezone
		// to = time.Now().Add(time.Hour * 5)
		to.UpdateFromTime(now.Add(time.Hour * 24).Truncate(time.Hour * 24))
	}

	page.SetPeriod(from, to)

	page.Fetch()

	size := page.Size()

	mapped := make(map[string]MapElement)
	groups := make([]string, 0)

	if size > 0 {
		for i := size; i > 0; {
			i--
			value := page.At(i)

			// 1234567890123456789
			// 2025-12-14T23:48:53
			grp := value.ConsumedAt.Date

			// value.ConsumedAt = value.ConsumedAt[11:]

			entry, ok := mapped[grp]

			if !ok {
				entry = MapElement{
					Values: make([]wholth.ConsumptionLog, 0),
				}
				mapped[grp] = entry
				groups = append(groups, grp)
				entry.NutrientAmountSum.Calories = 0
				entry.NutrientAmountSum.Proteins = 0
				entry.NutrientAmountSum.Fats = 0
				entry.NutrientAmountSum.Carbohydrates = 0
			}

			if 0.0 != value.NutrientAmount {
				entry.NutrientAmountSum.Calories += value.NutrientAmount
				entry.NutrientAmountSum.Calories = math.RoundToEven(entry.NutrientAmountSum.Calories)
			}

			entry.Values = append(entry.Values, value)

			mapped[grp] = entry
		}
	}

	// tz, tzErr := time.LoadLocation("Asia/Yekaterinburg")
	//
	// if nil != tzErr {
	// 	// todo log learn about panic
	// 	return
	// }

	htmlPage := ListConsumptionLogsPage{
		HtmlPage:     route.DefaultHtmlPage(r),
		Groups:       groups,
		ConsumedFrom: from,
		ConsumedTo:   to,
		Map:          mapped,
		Pagination:   page.Pagination(),
		SearchForm: util.SearchForm{
			Id:     "consumption_log-search-form",
			Action: "/consumption_log",
		},
		GroupId: GROUP_ID_MAIN,
	}
	htmlPage.Meta.Title = "Логи"
	htmlPage.Meta.Description = "Логи поедания"

	as_subdoc := q.Get("as_subdoc")

	if "" != as_subdoc {
		route.RenderHtmlTemplates(
			w,
			r,
			htmlPage,
			"templates/consumption_log/get/as_subdoc.html",

			"templates/utils/search.html",
			"templates/utils/paginator.html",
			"templates/utils/toggleable.html",

			"templates/consumption_log/get/form.html",
		)
	} else {
		route.RenderHtmlTemplates(
			w,
			r,
			htmlPage,
			"templates/index.html",

			"templates/utils/search.html",
			"templates/utils/paginator.html",
			"templates/utils/toggleable.html",
			"templates/utils/progress.html",

			"templates/consumption_log/get/content.html",
			"templates/consumption_log/get/form.html",
			"templates/consumption_log/post/form.html",
			"templates/consumption_log/post/result.html",

			"templates/food/get/as_subdoc/content.html",
			"templates/food/get/suggestion.html",
		)
	}
}

type PostConsumptionLogPage struct {
	route.HtmlPage
	util.Status
	PostForms []wholth.ConsumptionLogPostForm
	GroupId   string
}

func HttpPostConsumptionLog(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	var groups = make([]string, 0)

	if r.Form.Has("food_group") {
		groups = append(groups, r.Form["food_group"]...)
	}

	page := PostConsumptionLogPage{
		GroupId: GROUP_ID_MAIN,
	}

	if 0 == len(groups) || 100 < len(groups) {
		page.Status.Alias = "error"
		page.Status.Message = "Некорректное кол-во запрошенных изменений! (Мин=0 и Макс=100)"

		route.RenderHtmlTemplates(
			w,
			r,
			page,
			"templates/consumption_log/post/result.html",
			"templates/utils/progress.html",
		)
		return
	}

	sess_v := r.Context().Value(session.SessionKey)
	sess := sess_v.(session.HttpSession)

	forms := make([]wholth.ConsumptionLogPostForm, len(groups))

	for i, group_id := range groups {
		forms[i] = wholth.ConsumptionLogPostForm{
			Id:        r.PostForm.Get(fmt.Sprintf("food_group_%s_id", group_id)),
			FoodId:    r.PostForm.Get(fmt.Sprintf("food_group_%s_food_id", group_id)),
			FoodTitle: "",
			Mass:      r.PostForm.Get(fmt.Sprintf("food_group_%s_mass", group_id)),
			GroupId:   group_id,
			Active:    false,
		}

		forms[i].ConsumedAt = wholth.DateTimeCreate(
			r.PostForm.Get(fmt.Sprintf("food_group_%s_consumed_at_date", group_id)),
			r.PostForm.Get(fmt.Sprintf("food_group_%s_consumed_at_time", group_id)))

		_, consumedAtErr := forms[i].ConsumedAt.ToTime()

		if nil != consumedAtErr {
			forms[i].Active = true
			forms[i].Status.Alias = "error"
			forms[i].Status.Message = "Невалидная дата поедания!"
			continue
		}

		status, err := wholth.SaveConsumptionLog(&forms[i], sess.UserId)

		if nil != err {
			forms[i].Status.Alias = status
			forms[i].Status.Message = err.Error()
		} else {
			forms[i].Status.Alias = status
			forms[i].Status.Message = "Успешно сохранено!"
		}
	}

	page.HtmlPage = route.DefaultHtmlPage(r)
	page.PostForms = forms
	page.Meta.Title = "Логи"
	page.Meta.Description = "Логи поедания"
	page.Status.Alias = "success"
	page.Status.Message = "Успешно сохранено!"

	route.RenderHtmlTemplates(
		w,
		r,
		page,
		"templates/consumption_log/post/result.html",
		"templates/utils/progress.html",
	)
}

type BatchAction int

const (
	BatchDelete BatchAction = iota
	BatchPatch
)

func batchConsumptionLog(action BatchAction, w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	var msg = ""
	switch action {
	case BatchPatch:
		{
			msg = "изменять"
			break
		}
	case BatchDelete:
		{
			msg = "удалять"
			break
		}
	}

	if !r.PostForm.Has("consumption_log") {
		route.RenderHtmlTemplatesWithStatus(
			w,
			r,
			400,
			fmt.Sprintf("Нечего %s!", msg),
			"templates/400/index.html",
		)
		return
	}

	ids := r.PostForm["consumption_log"]

	if len(ids) <= 0 {
		route.RenderHtmlTemplatesWithStatus(
			w,
			r,
			400,
			fmt.Sprintf("Нечего %s!", msg),
			"templates/400/index.html",
		)
		return
	}

	sess_v := r.Context().Value(session.SessionKey)
	sess := sess_v.(session.HttpSession)

	var successes = 0
	var errors = make([]string, 0)
	for _, id := range ids {
		var err error = nil

		switch action {
		case BatchPatch:
			{
				msg = "изменено"
				mass := r.PostForm.Get(fmt.Sprintf("mass_%s", id))
				consumedAt := wholth.DateTimeCreate(
					r.PostForm.Get(fmt.Sprintf("consumed_at_date_%s", id)),
					r.PostForm.Get(fmt.Sprintf("consumed_at_time_%s", id)))
				err = wholth.UpdateConsumptionLog(r, id, mass, consumedAt.ToWholthFormat(), sess.UserId)
				break
			}
		case BatchDelete:
			{
				msg = "удалено"
				err = wholth.DeleteConsumptionLog(r, id, sess.UserId)
				break
			}
		}

		if nil != err {
			errors = append(errors, fmt.Sprintf("id=%s; %s", id, err.Error()))
		} else {
			successes++
		}
	}

	result := make([][2]string, int(math.Min(1, float64(successes)))+len(errors))

	if successes > 0 {
		result[0] = [2]string{"success", fmt.Sprintf("Успешно %s %dшт.", msg, successes)}
	}

	for i, error := range errors {
		result[successes+i] = [2]string{"error", error}
	}

	route.RenderHtmlTemplates(
		w,
		r,
		result,
		"templates/consumption_log/batch/result.html",
	)
}

func HttpPostConsumptionLogBatchPatch(w http.ResponseWriter, r *http.Request) {
	batchConsumptionLog(BatchPatch, w, r)
}

func HttpPostConsumptionLogBatchDelete(w http.ResponseWriter, r *http.Request) {
	batchConsumptionLog(BatchDelete, w, r)
}

func HttpPostConsumptionLogFoodMultiGet(w http.ResponseWriter, r *http.Request) {
	var root_template = "templates/consumption_log/post/food_multi_get.html"
	var text = r.PostFormValue("food_text_list")

	if "" == text {
		root_template = "templates/consumption_log/post/food_multi_get_q.html"
		text = r.PostFormValue("q")
	}

	result_container_id := r.PostFormValue("result_container_id")

	type MapElement struct {
		util.PaginatableList[wholth.Food]
		util.SearchForm
		util.Status
		GroupId string
		Mass    uint64
		Error   error
	}

	type ResultPage struct {
		route.HtmlPage
		Lines  []string
		Values []MapElement
	}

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
			GroupId:         strconv.FormatInt(int64(i-1), 10),
			Error:           err,
		}
		element.SearchForm.Action = "/consumption_log/food-multi-get"
		element.SearchForm.Method = "POST"
		element.SearchForm.Id = result_container_id

		if "" == element.SearchForm.Id {
			element.SearchForm.Id = fmt.Sprintf("food-search-sub-%d", i)
		}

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

		"templates/food/get/suggestion/as_grouped.html",

		"templates/consumption_log/post/result.html",

		"templates/utils/search.html",
		"templates/utils/paginator.html",
		"templates/utils/progress.html",
	)
}
