package main

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"sync"

	"github.com/k0kubun/pp"
)

var httpRequestBodyMap = make(map[int]string)
var mu sync.Mutex

func handlerSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Println("method not allowed")
		return
	}

	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("error in reading request:", err)
	}
	ID := rand.Int()
	mu.Lock()
	httpRequestBodyMap[ID] = string(httpRequestBody)
	mu.Unlock()

	fmt.Println("Sent message:", string(httpRequestBody))
	pp.Println("Map with messages:", httpRequestBodyMap)

}

func handlerDel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Println("method not allowed")
		return
	}

	idG, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("error in reading request:", err)
	}
	idGString := string(idG)
	id, err := strconv.Atoi(idGString)
	if err != nil {
		fmt.Println("error in convert string to int:", err)
	}

	val, ok := httpRequestBodyMap[id]
	if ok {
		fmt.Println("Deleted message:", val)

		mu.Lock()
		delete(httpRequestBodyMap, id)
		mu.Unlock()

		pp.Println("Map with messages:", httpRequestBodyMap)
	} else {
		fmt.Println("invalid key")
	}

}

func handlerAns(w http.ResponseWriter, r *http.Request) {
	intTemp, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("error in reading request", err)
	}
	newIntTemp := string(intTemp)
	num, err := strconv.Atoi(newIntTemp)
	if err != nil {
		fmt.Println("error in convert:", err)
	}

	fmt.Println("enterned num is", num)

	w.WriteHeader(num)
	w.Write([]byte(newIntTemp))

}

func handlerGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Println("method not allowed")
		return
	}

	pp.Println("Map with messages:", httpRequestBodyMap)
	for _, msg := range httpRequestBodyMap {
		mu.Lock()
		w.Write([]byte(msg + "\n"))
		mu.Unlock()
	}
}

func handlerGetId(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Println("method not allowed")
	}

	temp, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("some error in reading request", err)
	}
	nTemp := string(temp)
	id, err := strconv.Atoi(nTemp)
	if err != nil {
		fmt.Println("error in convert", err)
	}

	mu.Lock()
	value, ok := httpRequestBodyMap[id]
	if !ok {
		fmt.Println("not valid key")
		w.WriteHeader(404)
		w.Write([]byte("not valid key"))
	} else {
		w.Write([]byte(value))
	}
	mu.Unlock()
}

func main() {
	http.HandleFunc("/send", handlerSend)
	http.HandleFunc("/del", handlerDel)
	http.HandleFunc("/get", handlerGet)
	http.HandleFunc("/getId", handlerGetId)
	http.HandleFunc("/anstest", handlerAns)

	fmt.Println("Server is starting...")
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("problems with server:", err)
	}
}
