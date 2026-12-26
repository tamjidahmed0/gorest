package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

// import (
// 	"context"
// 	"fmt"
// 	"net/http"
// )

// func RequestId(next http.Handler) http.Handler {

// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

// 		id := r.PathValue("id")

// 		fmt.Println(id, "path value from middleware!")

// 		ctx := context.WithValue(r.Context() , "requestId", id)

// 		next.ServeHTTP(w , r.WithContext(ctx))

// 	})

// }


func RequestId () gin.HandlerFunc{

	return func(ctx *gin.Context) {

		fmt.Println("from gin middleware")
		ctx.Next()
	}

}




