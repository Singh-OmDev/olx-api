 package main 
  
  import  (

	 "log"
	  "net/http"
	  "time"

  )

// http server for health check 
   func main  () {
	 mux := http.NewServeMux()
	 mux.HandleFunc("GET /healthz", func (w http.ResponseWriter, r *http.Request) {
		  w.Header().Set ("Content-Type", "application/json")
	     w.WriteHeader(http.StatusOK)

		 w.Write([]byte(`{status: "ok"}`))
	 }	)
	  srv := http.Server {
		 Addr: ":8090",
		 Handler: mux,
		 	ReadTimeout: 5 * time.Second,
		 WriteTimeout: 10 * time.Second,
		  IdleTimeout: 15 * time.Second,
	  }




	 err :=srv.ListenAndServe ()
	  if err != nil {
		  log.Fatalf ("server failed : %v", err	)

	  }
   }