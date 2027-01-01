package clientapi

import (
	"database/sql"
	"fmt"
	"net/http"
)

// type Server struct {
// 	HttpServer *http.Server
// }

func Start(db *sql.DB) {
	mux := http.NewServeMux()

	RegisterRoutes(mux, db)

	fmt.Println("Server is running on  8080")

	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		fmt.Println("server failed", err)
	}

}
