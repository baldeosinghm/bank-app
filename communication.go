package main

import "fmt"

/*
Every go file must be part of a package so we need to add a
package above. That's how the different files are linked together
behind the scences by the go compiler.

By putting "package main" at the top, we now make this file
available to every file that has "package main".
*/

func presentOptions() {
	fmt.Println("What do you want to do?")
	fmt.Println("1. Check balance")
	fmt.Println("2. Deposit money")
	fmt.Println("3. Withdraw money")
	fmt.Println("4. Exit")
}
