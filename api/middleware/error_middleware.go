package middleware

import (
	"errors"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/errtax"
	"github.com/gin-gonic/gin"
)

func ErrorMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				var err error
				switch v := r.(type) {
				case error:
					err = v
				case string:
					err = errors.New(v)
				default:
					err = errors.New("unknown panic")
				}

				t := errtax.ToErrTax(err)
				defaultError(ctx, t, t.Code)
				return
			}
		}()

		ctx.Next()

		if ctx.Err() != nil {
			t := errtax.ToErrTax(ctx.Err())
			defaultError(ctx, t, t.Code)
			return
		}
	}
}

func defaultError(ctx *gin.Context, et *errtax.ErrTax, code errtax.Code) {
	statusCode := errtax.HTTPStatus(code)
	payload := gin.H{
		"error": gin.H{
			"code":    code,
			"message": errtax.PublicMessage(et),
		},
	}

	if et.Meta != nil {
		payload["error"].(gin.H)["meta"] = et.Meta
	}

	if et.Err != nil {
		payload["error"].(gin.H)["detail"] = et.Err.Error()
	}

	if et.Op != "" {
		payload["error"].(gin.H)["operation"] = et.Op
	}

	ctx.JSON(statusCode, payload)
}
