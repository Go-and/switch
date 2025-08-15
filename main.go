package main

import "fmt"

// func main() {
// 	name := "John"

// 	switch name {
//     case "Jordan":
// 		fmt.Println("Hello Jordan")
// 	case "Kate":
// 		fmt.Println("Hello Kate")
// 	case "John":
//         fmt.Println("Hello John")
//     default:
// 		fmt.Println("I don't you")
// 	}
// }
func main() {
	
    number := 10
	switch {
    case number > 1:
		fmt.Println("Numder is great than 1")
		fallthrough
	case number < 11:
		fmt.Println("Number < 11")
	}
}