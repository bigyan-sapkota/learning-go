package main

import (
	"fmt"
	"io"
	"os"
)

func main(){
	content := "This need to go in a file - SapkotaBigyan.com.np"

	file, err := os.Create("./mylocgofile.txt")

	checkNilErr(err)

	length, err := io.WriteString(file, content)

	checkNilErr(err)

	fmt.Println("Length is : ", length)
	defer file.Close()
	readFile("./mylocgofile.txt")
}

func readFile(filename string){
	databyte, err := os.ReadFile(filename)

	checkNilErr(err)

	fmt.Println("Text data inside the file is: \n", string(databyte))
}

func checkNilErr(err error){
	if err != nil{
		panic(err)
	}
}