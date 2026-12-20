package container

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	// "time"
	"wholth_go/logger"
)

// type Tag struct {
// 	Time time.Time
// 	Route string
// 	// ClientIp
// }

// func Str(tag *Tag) string {
// 	return fmt.Sprintf()
// }

type Container struct {
	Tag      string
	LogCount int
}

// func (c *Container) Log(severity logger.Severity, message string, errs ...error) {
// 	logger.Log(severity, fmt.Sprintf("[%s]%s", c.Tag, message), errs...)
// 	// logger.Log(severity, fmt.Sprintf("[%s][%s]", c.Tag, message), errs...)
// }

var ContainerKey *Container

var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

func randSeq(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func ContainerMiddleware(next http.Handler) http.Handler {
	// time.Now().UnixNano()
	return http.HandlerFunc(func(w http.ResponseWriter, _r *http.Request) {
		// tag := fmt.Sprintf(
		// 	"%d;%d",
		// 	time.Now().UnixNano(),
		// 	r.RemoteAddr,
		// )
		cont := Container{
			Tag: randSeq(5),
			// Tag:
			// Breadcrumbs: make([]string, 0),
			LogCount: 0,
		}
		ctx := context.WithValue(_r.Context(), ContainerKey, cont)

		r := _r.WithContext(ctx)
		debug := os.Getenv("DEBUG")
		if "" != debug {
			Log(r, logger.NOTICE, "<<<REQUEST_START>>>")
			Log(r, logger.DEBUG, r.RequestURI)
			Log(r, logger.DEBUG, r.Method)
			Log(r, logger.DEBUG, r.RemoteAddr)

			if "POST" == r.Method || "PATCH" == r.Method || "PUT" == r.Method || "DELETE" == r.Method {
				r.ParseForm()

				Log(r, logger.DEBUG, r.Form.Encode())

				// body := make([]byte, 1024*1024)
				//
				// n, err := r.Body.Read(body)
				//
				// if nil != err {
				// 	Log(r, logger.DEBUG, "<<<BODY_READ_ERROR>>>", err)
				// } else if n > 0 {
				// 	Log(r, logger.DEBUG, string(body[:]))
				// }
			}
		}

		next.ServeHTTP(w, r)

		if "" != debug {
			Log(r, logger.NOTICE, "<<<REQUEST_END>>>")
		}
	})
}

func Instance(r *http.Request) *Container {
	if nil == r {
		return nil
	}

	val, ok := r.Context().Value(ContainerKey).(Container)

	if ok {
		return &val
	}

	return nil

}

func Log(
	r *http.Request,
	severity logger.Severity,
	message string,
	errs ...error,
) {
	instance := Instance(r)

	if nil == instance {
		logger.Log(
			logger.EMERGENCY,
			fmt.Sprintf("0 xxxx %s", message),
			errs...,
		)
	} else {
		instance.LogCount = instance.LogCount + 1
		logger.Log(
			severity,
			fmt.Sprintf(
				"%d %s %s",
				instance.LogCount,
				instance.Tag,
				message,
			),
			errs...,
		)
	}
}

func StatusCodeFromSeverity(sev logger.Severity) int {
	switch sev {
	case logger.EMERGENCY:
		return http.StatusServiceUnavailable
	case logger.ALERT:
		return http.StatusInternalServerError
	case logger.CRITICAL:
		return http.StatusInternalServerError
	case logger.ERROR:
		return http.StatusInternalServerError
	case logger.WARNING:
		return http.StatusInternalServerError
	case logger.NOTICE:
		return http.StatusBadRequest
	case logger.INFO:
		return http.StatusOK
	case logger.DEBUG:
		return http.StatusOK
	}

	return http.StatusOK
}
