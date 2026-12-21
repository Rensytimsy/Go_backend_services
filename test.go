package main
import (
	"fmt"
	"strconv"
)


func square(n int) int {
	var res int = n * n
	return res
}



func main() {
	val, error := strconv.ParseFloat("3.45", 3)
	if error != nil {
		fmt.Println("conversion was not succesful!")
	}else{
		fmt.Println("conversion was succesful!")
	}
	
	fmt.Println(val * 3)
}
