package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
)

func main(){
	PerformPostFormRequest()
}

func PerformPostJsonRequest(){
	const myUrl = "https://jsonplaceholder.typicode.com/posts"

	// fake json payload

	requestBody := strings.NewReader(`
	{
		"title" : "bigyan",
		"body" : "post request at go",
		"userId" : 123
	}
	`)

	response, err := http.Post(myUrl, "application/json", requestBody)

	if err !=nil {
		panic(err)
	}

	defer response.Body.Close()

	content, err := ioutil.ReadAll(response.Body)

	if err !=nil{
		panic(err)
	}

	fmt.Println(string(content))
}

func PerformPostFormRequest(){
	const myUrl = "https://jsonplaceholder.typicode.com/posts"

	data := url.Values{}

	data.Add("title", "bigyan")
	data.Add("body", "fat")
	data.Add("userId", "1")

	response , err := http.PostForm(myUrl, data)
	
	if err != nil{
		panic(err)
	}

	defer response.Body.Close()
	content , _ := ioutil.ReadAll(response.Body)

	fmt.Println(string(content))

}