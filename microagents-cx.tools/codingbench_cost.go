package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// modelPrice is the price of a model in US dollars per million tokens.
// Without their own prices, cache reads cost 10 percent of input and cache
// writes 125 percent, as at Anthropic.
type modelPrice struct {
	input, output         float64
	cacheRead, cacheWrite float64
}

var modelPrices = map[string]modelPrice{
	"claude-haiku-5-5":  {input: 0.10, output: 0.50},
	"claude-sonnet-5-5": {input: 2, output: 10},
	"claude-opus-5-5":   {input: 4, output: 20},
}

// openRouterModelsURL is OpenRouter's public model list, which carries the
// price of each model per token.
const openRouterModelsURL = "https://openrouter.ai/api/v1/models"

// modelPricesOpenRouterLoad adds the prices of the OpenRouter model list
// at url to modelPrices.
func modelPricesOpenRouterLoad(url string) error {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("openrouter prices: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("openrouter prices: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("openrouter prices: %s answered %d", url, resp.StatusCode)
	}
	prices, err := modelPricesOpenRouterParse(body)
	if err != nil {
		return err
	}
	for name, price := range prices {
		modelPrices[name] = price
	}
	return nil
}

// modelPricesOpenRouterParse reads the prices of an OpenRouter model list,
// whose prices are US dollars per token as decimal strings.
func modelPricesOpenRouterParse(body []byte) (map[string]modelPrice, error) {
	var list struct {
		Data []struct {
			ID      string `json:"id"`
			Pricing struct {
				Prompt          string `json:"prompt"`
				Completion      string `json:"completion"`
				InputCacheRead  string `json:"input_cache_read"`
				InputCacheWrite string `json:"input_cache_write"`
			} `json:"pricing"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, fmt.Errorf("openrouter prices: %w", err)
	}
	perMillion := func(s string) (float64, error) {
		if s == "" {
			return 0, nil
		}
		v, err := strconv.ParseFloat(s, 64)
		return v * 1e6, err
	}
	prices := map[string]modelPrice{}
	for _, m := range list.Data {
		var p modelPrice
		var errs [4]error
		p.input, errs[0] = perMillion(m.Pricing.Prompt)
		p.output, errs[1] = perMillion(m.Pricing.Completion)
		p.cacheRead, errs[2] = perMillion(m.Pricing.InputCacheRead)
		p.cacheWrite, errs[3] = perMillion(m.Pricing.InputCacheWrite)
		for _, err := range errs {
			if err != nil {
				return nil, fmt.Errorf("openrouter prices of %s: %w", m.ID, err)
			}
		}
		if p.cacheRead == 0 {
			p.cacheRead = p.input
		}
		if p.cacheWrite == 0 {
			p.cacheWrite = p.input
		}
		prices[m.ID] = p
	}
	if len(prices) == 0 {
		return nil, fmt.Errorf("openrouter prices: the list holds no models")
	}
	return prices, nil
}

// modelPriceFind is the price of model, also when the name carries a
// suffix after the priced name, such as a date.
func modelPriceFind(model string) (modelPrice, bool) {
	if price, found := modelPrices[model]; found {
		return price, true
	}
	for name, price := range modelPrices {
		if strings.HasPrefix(model, name+"-") {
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
		cacheRead, cacheWrite := price.cacheRead, price.cacheWrite
		if cacheRead == 0 && cacheWrite == 0 {
			cacheRead, cacheWrite = price.input*0.1, price.input*1.25
		}
		total += (float64(r.tokensIn)*price.input +
			float64(r.tokensCacheRead)*cacheRead +
			float64(r.tokensCacheWrite)*cacheWrite +
			float64(r.tokensOut)*price.output) / 1e6
	}
	return total, nil
}

// modelPriceLoad makes sure model has a price for a report, loading the
// OpenRouter list at url for an OpenRouter model ID such as qwen/qwen3.8-27b.
func modelPriceLoad(model, url string) error {
	if _, found := modelPriceFind(model); found || !strings.Contains(model, "/") {
		return nil
	}
	return modelPricesOpenRouterLoad(url)
}
