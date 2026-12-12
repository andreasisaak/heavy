package foreign

import "github.com/andreasisaak/heavy/internal/lists"

func MainCheckout(directory string) (string, error) {
	checkout, found, err := lists.FindCheckout(directory)
	if err != nil || !found {
		return "", err
	}
	return checkout.Main, nil
}
