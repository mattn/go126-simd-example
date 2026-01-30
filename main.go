// GOEXPERIMENT=simd go run main.go
package main

import (
	"fmt"
	"simd/archsimd"
)

func main() {
	// 配列から SIMD ベクタをロード
	arrA := [4]float32{1.0, 2.0, 3.0, 4.0}
	arrB := [4]float32{5.0, 6.0, 7.0, 8.0}
	a := archsimd.LoadFloat32x4(&arrA)
	b := archsimd.LoadFloat32x4(&arrB)

	// 4つの float32 をまとめて加算
	c := a.Add(b)
	var resultAdd [4]float32
	c.Store(&resultAdd)
	fmt.Println("Add:", resultAdd) // [6, 8, 10, 12]

	// 乗算
	d := a.Mul(b)
	var resultMul [4]float32
	d.Store(&resultMul)
	fmt.Println("Mul:", resultMul) // [5, 12, 21, 32]
}
