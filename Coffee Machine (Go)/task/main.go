package main

import (
	"fmt"
	"io"
	"math"
)

func main() {

	var state = map[string]int{
		"water":  400,
		"milk":   540,
		"coffee": 120,
		"cups":   9,
		"money":  550,
	}

	exit := false
	for !exit {
		fmt.Println("\nWrite action (buy, fill, take, remaining, exit): ")
		var action string
		_, err := fmt.Scan(&action)
		if err == io.EOF {
			fmt.Println("Error!!!")
			continue
		}

		exit = handleAction(action, &state)
	}
}

func handleAction(action string, state *map[string]int) bool {
	exit := false
	switch action {
	case "buy":
		handleBuy(state)
	case "fill":
		handleFill(state)
	case "take":
		handleTake(state)
	case "remaining":
		printCurrentSate(state)
	case "exit":
		exit = handleExit()
	}
	return exit
}

func handleExit() bool {
	return true
}

func handleBuy(state *map[string]int) {
	fmt.Println("\nWhat do you want to buy? 1 - espresso, 2 - latte, 3 - cappuccino, back - to main menu: ")
	var option string
	var size int
	var messageResources = ""
	_, errOption := fmt.Scan(&option)
	if errOption != nil {
		fmt.Println("Error:", errOption)
		return
	}
	fmt.Println("What size do you want? 1 - Small, 2 - Medium, 3 - Large")
	_, errSize := fmt.Scan(&size)
	if errSize != nil {
		fmt.Println("Error:", errOption)
		return
	}
	if size < 1 || size > 3 {
		fmt.Printf("Size %d incorrect\n", size)
		return
	}
	switch option {
	case "1":
		messageResources = consumeEspresso(state, size)
	case "2":
		messageResources = consumeLatte(state, size)
	case "3":
		messageResources = consumeCappuccino(state, size)
	case "back":
		// do nothing
	}
	if messageResources != "" {
		messageResources = "Sorry, not enough " + messageResources + "!"
	} else {
		messageResources = "I have enough resources, making you a coffee!"
	}
	fmt.Println(messageResources)
}

func consumeEspresso(state *map[string]int, size int) string {
	var espressoResource = map[string]int{
		"water":  -250,
		"coffee": -16,
		"money":  4,
		"cups":   -1,
	}
	espressoResource = calculateConsumeBySize(espressoResource, size)
	return sumResource(state, espressoResource)
}

func consumeLatte(state *map[string]int, size int) string {
	var latteResource = map[string]int{
		"water":  -350,
		"coffee": -20,
		"milk":   -75,
		"money":  7,
		"cups":   -1,
	}
	latteResource = calculateConsumeBySize(latteResource, size)
	return sumResource(state, latteResource)
}

func consumeCappuccino(state *map[string]int, size int) string {
	var cappuccinoResource = map[string]int{
		"water":  -200,
		"milk":   -100,
		"coffee": -12,
		"money":  6,
		"cups":   -1,
	}
	cappuccinoResource = calculateConsumeBySize(cappuccinoResource, size)
	return sumResource(state, cappuccinoResource)
}

func calculateConsumeBySize(consume map[string]int, size int) map[string]int {
	var increasePercentage = float64((size * 20.0) / 100.0)
	var standardValue = increasePercentage + 0.8 // 1.0 small 1.2 medium // 1.4 Large
	var consumeSized = make(map[string]int)
	for key, value := range consume {
		consumeSized[key] = int(math.Round(float64(value) * standardValue))
	}
	return consumeSized
}

func checkResources(state *map[string]int, consume map[string]int) (bool, string) {
	for key, value := range consume {
		var tempValue = (*state)[key] + value
		if tempValue < 0 {
			return false, key
		}
	}
	return true, ""
}

func sumResource(state *map[string]int, consume map[string]int) string {
	canConsume, message := checkResources(state, consume)
	if !canConsume {
		return message
	}
	for key, value := range consume {
		(*state)[key] += value
	}
	return message
}

func handleFill(state *map[string]int) {
	refillState("water", "Write how many ml of water you want to add:", state)
	refillState("milk", "Write how many ml of milk you want to add:", state)
	refillState("coffee", "Write how many grams of coffee beans you want to add:", state)
	refillState("cups", "Write how many disposable cups you want to add: ", state)
}

func refillState(key string, message string, state *map[string]int) {
	fmt.Println(message)
	var amount int
	_, errAmount := fmt.Scan(&amount)
	if errAmount != nil {
		fmt.Println("Error reading amount", errAmount)
		return
	}
	(*state)[key] += amount
}

func handleTake(state *map[string]int) {
	var money = (*state)["money"]
	(*state)["money"] = 0
	fmt.Printf("I gave you $%d\n", money)
}

func printCurrentSate(stateInfo *map[string]int) {
	var state = *stateInfo
	fmt.Println("\nThe coffee machine has: ")
	fmt.Printf("%d ml of water\n", state["water"])
	fmt.Printf("%d ml of milk\n", state["milk"])
	fmt.Printf("%d g of coffee beans\n", state["coffee"])
	fmt.Printf("%d dispossable cups\n", state["cups"])
	fmt.Printf("$%d of money\n", state["money"])
}
