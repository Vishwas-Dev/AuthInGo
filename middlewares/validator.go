package middlewares

import (
	"AuthInGo/dto"
	"AuthInGo/utils"
	"fmt"
	"net/http"
)

func RequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.LoginUserReqeustDTO // define the type of payload you expect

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
		next.ServeHTTP(w, r)

	})
}
