package main

import (
	"fmt"

	"github.com/FebryanHernanda/minitask-day2-week8-koda3/internals/task1"
	"github.com/FebryanHernanda/minitask-day2-week8-koda3/internals/task2"
	"github.com/FebryanHernanda/minitask-day2-week8-koda3/internals/task3"
)

func main() {
	/*======================================================================== Task 1 */
	readFile := task1.ReadFile("internals/task1/read.txt")
	/* Test Path to Directory */
	// readFile := task1.ReadFile(".")
	if readFile != nil {
		fmt.Println(readFile.Error())
	}
	/*======================================================================== Task 1 */

	/*======================================================================== Task 2 */
	userData := task2.NewPerson("John Sitompul", "Medan", "081394562323")
	/* Show All Data */
	userData.ShowPerson()

	/* Greetings */
	userData.Greet()
	userData.SetName("Erdinal Radja Guk Guk")
	userData.Greet()
	/*======================================================================== Task 2 */

	/* ========================================================================Task 3 */
	/* Bank Payment */
	bca := task3.BankPayment{BankName: "BCA"}
	payment1 := task3.Checkout([]int{3000}, bca)
	if payment1 != nil {
		fmt.Println(payment1.Error())
	}
	/* Online Payment */
	dana := task3.OnlinePayment{WalletName: "DANA"}
	payment2 := task3.Checkout([]int{4000, 2000}, dana)
	if payment2 != nil {
		fmt.Println(payment2.Error())
	}

	/* Fake Payment Test */
	fake := &task3.FakePayment{}
	payment3 := task3.Checkout([]int{5000, 6000}, fake)
	if payment3 != nil {
		fmt.Println(payment3.Error())
	}
	fmt.Printf("List payment must be pay %d\n", fake.History)
	/*======================================================================== Task 3 */
}
