package main
import "fmt"


func add(a int ,b int) int{
 // sum:=a+b
	return a+b;
}

func main() {
	fmt.Println("Nasir Hello ")
	var a=10;
	b:=20
	var ans=add(a,b)
	fmt.Println(ans)
}