package main

import (
    "fmt"
    /*"io"
    m "math"
    "net/http"
    _ "net/http/pprof"
    "os"
    "strconv"*/
)

func main() {
	fmt.Println("Hello World!")
    beyondHello()
}

func beyondHello() {
    var x int
    x = 3
    y := 4
    sum, prod := learnMultiple(x, y)
    fmt.Println("sum: ", sum, "prod: ", prod)
    var zeroInt int
    var zeroStr string
    var zeroBool bool
    fmt.Println(zeroInt, zeroStr, zeroBool)
    //learnTypes()
}

func learnMultiple(x, y int)(sum, prod int) {
    return x + y, x * y
}
/*
func learnTypes() {
    str := "Learn Go!"

    s2 := `A  "raw" string literal
    can include line breaks`

    g := 'Σ'
    f := 3.14159
    c := 3 + 4i

    var u uint = 7
    var pi float32 = 22. / 7

    n := byte('\n')

    var a4 [4]int
    a5 := [...]int{3, 1, 5, 10, 100}

    a4_cpy := a4
    a4_cpy[0] := 25
    fmt.Println(a4[0] == a4_cpy[0])

    s3 := []int{4, 5, 9}
    s4 := make([]int,4)
    var d2 [][]float64
    bs := []byte("a slice")

    s3_cpy := s3
    s3_cpy[0] = 0
    fmt.Println(s3_cpy[0] == s3[0])

    s := []int{1, 2, 3}
    s = append(s, 4, 5, 6)
    fmt.Println(s)

    s = append(s, []int{7, 8, 9}...)
    fmt.Println(s)

    p, q := learnTypes()
    fmt.Println(*p, *q)

    m := map[string]int{"three": 3, "four": 4}
    m["one"] = 1

    m["key not present"]
    if val, ok := m["one"]; ok{
        fmt.Println("it exists")
    }

    _, _, _, _, _, _, _, _, _, _ = str, s2, g, f, u, pi, n, a5, s4, bs

    file, _ := os.Create("output.txt")
    fmt.Fprint(file, "this is how you write in a file btw")
    file.Close()

    fmt.Println(s, c, a4, s3, d2, m)

    learnFlowControl()
}

func learnNamedReturns(x, y int)(z int){
    z = x * y
    return
}

func learnMemory(p, q *int){
    p = new(int)

    s := make([]int, 20)
    s[3] = 7
    r := -2
    return &s[3], &r
}

func expensiveComputation() float64 {
    m.Exp(10)
}

func learnFlowControl() {
    if true {
        fmt.Println("told ya")
    }
}*/