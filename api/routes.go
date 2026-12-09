package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/lex1p/profmod-go/app"
)

type response struct {
	Content string 
	Status int 
}

func Routes()  {
	 mux := http.NewServeMux();

	 mux.HandleFunc("GET /sanitize/{badword}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet{
			fmt.Fprintf(w, "Method not allowed: %s", r.Method)
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		badWord := r.PathValue("badword");
		sanitize := &app.ProfMod{}

		resp := &response{
			Content: sanitize.Sanitize(badWord),
			Status: http.StatusOK,
		}
		

		err := json.NewEncoder(w).Encode(resp);

		if err != nil{
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintln(w, "Internal server error Errror");
			return
		}
	 })

	 http.ListenAndServe(":5050", mux);
}

