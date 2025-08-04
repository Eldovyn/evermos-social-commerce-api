package middleware

import (
	jwtware "github.com/gofiber/contrib/jwt"
)

var JwtSecret = []byte("1234567890")

var JwtMiddleware = jwtware.New(jwtware.Config{
	SigningKey: jwtware.SigningKey{
		Key: JwtSecret,
	},
})
