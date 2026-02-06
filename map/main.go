package main

func main(){
	mp :=make(map[string]int);
	mp["Nasir"]=100
	mp["Nahid"]=200
	mp["Karim"]=400
	for index,value:= range mp{
		println("Here is marks:",value)
		println("Here is index:",index)
	}


	m2:=map[string] int{
		"habib":22,
		"jolil":33,
		"hasan":44,
	}
	for key,value:=range m2{
		println("First print map key ",key)
		println("Then print those key value :",value)
	}
// Checking if a key exists
   value,exists:=m2["Nasir"]
   println(value)
   println("IS key is exists: ",exists)

   value2,exists2:=m2["habib"]
   println(value2)
   println("IS key is exists: ",exists2)
}

