package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// Tracing genera un request id y lo coloca en el contexto.
func Tracing() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		// 1) Intentamos reutilizar un request ID previo si la cadena lo trae.
		reqID := ctx.GetRespHeader(fiber.HeaderXRequestID)
		if reqID == "" {
			reqID = ctx.Get(fiber.HeaderXRequestID)
		}
		// 2) Si no existe, generamos un UUID.
		if reqID == "" {
			reqID = uuid.NewString()
		}

		// 3) Guardamos el identificador en el contexto y propagamos el header.
		ctx.Locals(RequestIDKey, reqID)
		ctx.Set(fiber.HeaderXRequestID, reqID)

		return ctx.Next()
	}
}
