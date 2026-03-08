package main

import (
	"encoding/json"
	"fmt"
)

type Course struct{
	Name string `json:"courseName"`
	Price int `json:"cost"`
	Platform string `json:"website"`
	Password string `json:"-"`
	Tags []string `json:"tags,omitempty"`
}

func main(){
	fmt.Println("Welcome to json video")
	DecodeJson()

}

func EncodeJson(){
	locCourses := []Course{
		{"ReactJs Bootcamp", 300, "LearCodeOnline.in", "admin123", []string{"web", "js"}},
		{"NextJs Bootcamp", 400, "LearCodeOnline.in", "abc123", []string{"csr", "js"}},
		{"NodeJs", 800, "LearCodeOnline.in", "bcd123", nil},
	}

	finalJson, err := json.MarshalIndent(locCourses, "", "\t")

	if err != nil{
		panic(err)
	}

	fmt.Printf("%s\n", finalJson)
}

func DecodeJson(){
	jsonDataFromWeb := []byte(`
	{
		"courseName": "ReactJs Bootcamp",
		"cost": 300,
		"website": "LearCodeOnline.in",
		"tags": ["web","js"]
    }
	`)

	var lcoCourse Course

	checkValid := json.Valid(jsonDataFromWeb)

	if checkValid{
		fmt.Println("JSON was valid")
		json.Unmarshal(jsonDataFromWeb, &lcoCourse)
		fmt.Printf("%#v\n", lcoCourse)
	} else {
		fmt.Println("JSON was not valid")
	}

	// some cases where you just want to add data to key value pair

	var myOnlineData map[string]interface{}
	json.Unmarshal(jsonDataFromWeb, &myOnlineData)
	fmt.Printf("%#v\n", myOnlineData)

	for k, v := range myOnlineData{
		fmt.Printf("Key is %v and value is %v and Type is %T \n", k , v, v)
	}
}