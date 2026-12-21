package main

import "testing"

func TestBoundaries(t *testing.T) {
    for _,c:=range [][5]int{{23,3,10,20,23},{10,2,10,10,10},{0,1,1,0,0}} {
        for i:=0;i<2;i++ {
            a,b,e:=Page(c[0],c[1],c[2])
            if e!=nil || a!=c[3] || b!=c[4] { t.Fatal(c) }
        }
    }
    if _,_,e:=Page(1,0,1);e!=ErrRange { t.Fatal("zero page") }
}

func FuzzRange(f *testing.F){
    f.Add(10,1,2)
    f.Add(12,int(^uint(0)>>1),80)
    f.Add(-1,0,0)
    f.Fuzz(func(t *testing.T,n,p,s int){
        a,b,e:=Page(n,p,s)
        if e==nil && (a<0 || a>b || b>n || b-a>s) { t.Fatal(a,b) }
    })
}
