package main

import "fmt"

func main(){
	age := 32 //regular variable
	fmt.Println("age: ", age)

	agePointer := &age

	editAgeToAdultYears(agePointer)
	fmt.Println(age)

}

func editAgeToAdultYears(age *int){
	//return *age - 18
	*age = *age - 18
}