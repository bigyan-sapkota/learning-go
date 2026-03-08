package main

import (
	"fmt"
	"net/url"
)

const myurl string = "https://loc.dev/learn?coursename=reactjs&paymentId=ab123"

func main(){
	fmt.Println("Welcome to handling urls in golang")

	fmt.Println(myurl)

	// parsing the url
	result, _ := url.Parse(myurl)

	// fmt.Println(result.Scheme)
	// fmt.Println(result.Host)
	// fmt.Println(result.Path)
	// fmt.Println(result.RawQuery)
	// fmt.Println(result.Port())

	qparams := result.Query()
	fmt.Printf("The type of query params are : %T", qparams)

	fmt.Println(qparams["coursename"])

	for _, value := range qparams{
		fmt.Println("Params is : ", value)
	}

	partsOfUrl := &url.URL{
		Scheme : "https",
		Host : "lco.dev",
		Path: "/learn",
		RawPath: "user=bigyan",
	}

	anotherUrl := partsOfUrl.String();
	fmt.Println(anotherUrl)
}

func checkError(err error){
	if err != nil{
		panic(err)
	}
}