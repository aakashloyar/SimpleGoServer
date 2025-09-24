package main
import (
	"fmt"
	"net/http"
	"log"
)
func formHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Fprintf(w, "ParseForm() err: %v", err)
		return
	}
	fmt.Fprintf(w, "POST request successful")
	name := r.FormValue("name")
	address := r.FormValue("address")
	fmt.Fprintf(w, "Name = %s\n", name)
	fmt.Fprintf(w, "Address = %s\n", address)
}
// func formHandler(w http.ResponseWriter, r *http.Request) {
// 	if err:= r.ParseForm(); err!=nil {
// 		fmt.Fprintf(w,"ParseForm() err: %v",err)
// 		return;
// 	}
// 	fmt.Fprintf(w,"Post request Successful")
// 	name:=r.FormValue("name")
// 	address:=r.FormValue("address")
// 	fmt.Fprintf(w,"Name is %s",name)
// 	fmt.Fprintf(w,"Address is %s",address)
// }
func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path!="/hello" {
		http.Error(w,"Not found",http.StatusNotFound)
		return;
	}
	if r.Method!="GET" {
		http.Error(w,"Wrong Method",http.StatusMethodNotAllowed)
		return;
	}
	fmt.Fprintf(w,"Hello world")
}
func main() {
	fileServer:=http.FileServer(http.Dir("./static"))
	http.Handle("/",fileServer)
	http.HandleFunc("/hello",helloHandler)
	http.HandleFunc("/form",formHandler)
	fmt.Printf("server listening on Port 8000")
	if err:= http.ListenAndServe(":8000",nil); err!=nil {
		log.Fatal(err)
	}
}