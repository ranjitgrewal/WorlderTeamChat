package main

import (
	"fmt"
	"log"
	"net/http"
	"testing"
	chatSdk "chatSdk"

)

func TestServerHubRun(t *testing.T) {
	fmt.Println("Testing TestServerHubRun...........")
	hub := chatSdk.NewHub()
	go hub.Run()

}
// //Test Server startup and shut down 
// func TestServerMain_Shut(t *testing.T) {
// 	fmt.Println("Testing TestServerHubRun...........")

//     server := &http.Server{Addr: ":8080", Handler: func(w http.ResponseWriter, r *http.Request) { ServeWs(hub, w, r)}}
//     go func() {
//         if err := server.ListenAndServe(); err != nil {
//             // handle err
//         }
//     }()

//     // Setting up signal capturing
//     stop := make(chan os.Signal, 1)
//     signal.Notify(stop, os.Interrupt)

//     // Waiting for SIGINT (kill -2)
//     <-stop

//     ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//     defer cancel()
//     if err := server.Shutdown(ctx); err != nil {
//         // handle err
// 		fmt.Println("Cannot shutdown server......")
//     }

//     // Wait for ListenAndServe goroutine to close.


// }

func TestServerMainInvalidRoute(t *testing.T) {
	fmt.Println("Testing TestServerHubRun...........")
	hub := chatSdk.NewHub()
	go hub.Run()
	http.HandleFunc("/wsNot", func(w http.ResponseWriter, r *http.Request) {
		ServeWs(hub, w, r)
	})

	log.Println("Server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}

}