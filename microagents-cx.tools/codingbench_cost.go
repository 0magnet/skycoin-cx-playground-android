package main

import (
	"fmt"
	"strings"
)

// modelPrice is the price of a model in US dollars per million tokens.
// Cache reads cost 10 percent of input and cache writes 125 percent.
type modelPrice struct {
	input, output float64
}

var modelPrices = map[string]modelPrice{
	"claude-haiku-5-5":  {0.10, 0.50},
	"claude-sonnet-5-5": {2, 10},
	"claude-opus-5-5":   {4, 20},
}

// modelPriceFind is the price of model, also when the name carries a
// suffix after the priced name, such as a date.
func modelPriceFind(model string) (modelPrice, bool) {
	for name, price := range modelPrices {
		if model == name || strings.HasPrefix(model, name+"-") {
			return price, true
		}
	}
	return modelPrice{}, false
}

// tapeCostUSD is the cost of the model rounds of a tape, priced by the
// model each reply names, else fallback. A round with no usage costs
// nothing, and a round whose model has no price is an error.
func tapeCostUSD(rounds []tapeRound, fallback string) (float64, error) {
	var total float64
	for _, r := range rounds {
		if !r.usage {
			continue
		}
		model := r.model
		if model == "" {
			model = fallback
		}
		price, found := modelPriceFind(model)
		if !found {
			return total, fmt.Errorf("no price for model %q", model)
		}
		total += (float64(r.tokensIn)*price.input +
			float64(r.tokensCacheRead)*price.input*0.1 +
			float64(r.tokensCacheWrite)*price.input*1.25 +
			float64(r.tokensOut)*price.output) / 1e6
	}
	return total, nil
}
