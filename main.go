package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Println("Not a quad function")
		return
	}

	quadX := strings.Split(strings.TrimSpace(string(input)), "\n")

	if len(quadX) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	x := len(quadX[0])
	y := len(quadX)

	quadA1, quadB1, quadC1, quadD1, quadE1 := QuadResult(x, y)

	quadA := ByteToString(quadA1)
	quadB := ByteToString(quadB1)
	quadC := ByteToString(quadC1)
	quadD := ByteToString(quadD1)
	quadE := ByteToString(quadE1)

	count := 0 

	if QuadAreEqualTo(quadX, quadA) {
		fmt.Printf("[quadA] [%v] [%v]", x, y)
		count++
	}
	if QuadAreEqualTo(quadX, quadB) {
		if count > 0 {
			fmt.Printf(" || ")
		}
		fmt.Printf("[quadB] [%v] [%v]", x, y)
		count++
	}
	if QuadAreEqualTo(quadX, quadC) {
		if count > 0 {
			fmt.Printf(" || ")
		}
		fmt.Printf("[quadC] [%v] [%v]", x, y)
		count++
	}
	if QuadAreEqualTo(quadX, quadD) {
		if count > 0 {
			fmt.Printf(" || ")
		}
		fmt.Printf("[quadD] [%v] [%v]", x, y)
		count++
	}
	if QuadAreEqualTo(quadX, quadE) {
		if count > 0 {
			fmt.Printf(" || ")
		}
		fmt.Printf("[quadE] [%v] [%v]", x, y)
		count++
	}

	if count == 0 {
		fmt.Println("Not a quad function")
	} else {
		fmt.Println()
	}
}

func QuadResult(x, y int) ([]byte, []byte, []byte, []byte, []byte) {
	quadA, _ := exec.Command("./quadA", fmt.Sprintf("%d", x), fmt.Sprintf("%d", y)).Output()
	quadB, _ := exec.Command("./quadB", fmt.Sprintf("%d", x), fmt.Sprintf("%d", y)).Output()
	quadC, _ := exec.Command("./quadC", fmt.Sprintf("%d", x), fmt.Sprintf("%d", y)).Output()
	quadD, _ := exec.Command("./quadD", fmt.Sprintf("%d", x), fmt.Sprintf("%d", y)).Output()
	quadE, _ := exec.Command("./quadE", fmt.Sprintf("%d", x), fmt.Sprintf("%d", y)).Output()
	return quadA, quadB, quadC, quadD, quadE
}

func ByteToString(quad []byte) []string {
	text := string(quad)
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return lines
}

func QuadAreEqualTo(givenQuad []string, functionQuad []string) bool {
	str1 := strings.Join(givenQuad, "\n")
	str2 := strings.Join(functionQuad, "\n")
	return str1 == str2
}
