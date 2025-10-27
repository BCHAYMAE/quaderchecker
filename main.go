package main

import (
	"fmt"
	"io" //to read all data from stdin
	"os" // to access arguments andstdin
	"os/exec" //to run external program
	"strings" //to manipulate and compare strings
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Println("Not a quad function")
		return
	}
	//reads everything the user pipes or types into the program
	/*the output of one becomes the input of the other.
	So when writing ./quadA 4 3 | go run .
	it means my quadchecker reads the pattern generated 
	by quadA through standard input*/

	quadX := strings.Split(strings.TrimSpace(string(input)), "\n")
	//converts bytes to string
	//remove extra space/newlines from the start and the end
	//split the text into a slice of strings

	if len(quadX) == 0 {
		fmt.Println("Not a quad function")
		return
	}
	//if the input is empty not a quad

	x := len(quadX[0])
	y := len(quadX)
	//know we know the mesure of the quad 
	//x → length of the first line → number of columns (here 4).
	//y → total number of elements in the slice → number of rows (here 3).


	quadA1, quadB1, quadC1, quadD1, quadE1 := QuadResult(x, y)
	//this runs programs (quad a b c d e)

	quadA := ByteToString(quadA1)
	quadB := ByteToString(quadB1)
	quadC := ByteToString(quadC1)
	quadD := ByteToString(quadD1)
	quadE := ByteToString(quadE1)

	count := 0 
//checks if your input quadX is identical to any of the generated quads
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
//each line execute one of the compiled quad func
//pass the x and y as argument
//draw the shape
//return all 5 outputs as bytes slices

func ByteToString(quad []byte) []string {
	text := string(quad)
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return lines
} 
//string(quad) converts the raw bytes into a Go string so we can work with it as text
//strings.TrimSpace removes any extra whitespace or newlines at the beginning or end This avoids empty lines affecting the comparison
//strings.Split(..., "\n") splits the string at every newline character creating a slice of strings — each string is one row of the quad

func QuadAreEqualTo(givenQuad []string, functionQuad []string) bool {
	str1 := strings.Join(givenQuad, "\n")
	str2 := strings.Join(functionQuad, "\n")
	return str1 == str2
}
//purpose: compare two quads line by line to see if they are exactly the same
