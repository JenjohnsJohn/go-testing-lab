package main

import (
    "errors"
    "fmt"
)

var ErrRange=errors.New("invalid pagination")

func Page(total,page,size int)(int,int,error){
    if total<0 || page<1 || size<1 || size>100 { return 0,0,ErrRange }
    if page-1>total/size { return total,total,nil }
    start:=(page-1)*size
    return start,start+min(size,total-start),nil
}

func main(){ fmt.Println(Page(23,3,10)) }
