package middlewares

import (
	"AuthInGo/dto"
	"AuthInGo/utils"
	"context"
	"fmt"
	"net/http"
)

func UserLoginRequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.LoginUserRequesttDTO // define the type of payload you expect

		fmt.Println("payload 1:", &payload)
		//read and decode the JSON body into the payload
		if err := utils.ReadJsonResponse(r, &payload); err != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid Request Body", err)
			return
		}

		fmt.Println("payload 2:", &payload)
		//Validate the payload using the Validator instance
		if err := utils.Validate.Struct(payload); err != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Validation failed", err)
			return
		}
		fmt.Println("payload 3:", &payload)

		req_context := r.Context()                                // ORIGINAL context coming for the current request
		ctx := context.WithValue(req_context, "payload", payload) // Create a new context with the payload
		next.ServeHTTP(w, r.WithContext(ctx))                     // call the next handler in the chain
	})

}

func UserCreateRequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.CreateUserRequestDTO // define the type of payload you expect

		//read and decode the JSON body into the payload
		if err := utils.ReadJsonResponse(r, &payload); err != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid Request Body", err)
			return
		}

		//Validate the payload using the Validator instance
		if err := utils.Validate.Struct(payload); err != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Validation failed", err)
			return
		}

		req_context := r.Context()                                // ORIGINAL context coming for the current request
		ctx := context.WithValue(req_context, "payload", payload) // Create a new context with the payload
		next.ServeHTTP(w, r.WithContext(ctx))                     // call the next handler in the chain
	})

}
