package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Delivery struct {
	OrderID      string `json:"orderId"`
	AgentAge     string `json:"agentAge"`
	Area         string `json:"area"`
	DeliveryTime string `json:"deliveryTime"`
}

func loadDeliveries(path string, limit int) ([]Delivery, error) {
	var file, err = os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var reader = csv.NewReader(file)
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("header CSV: %w", err)
	}
	var indexes = map[string]int{}
	for index, name := range header {
		indexes[strings.TrimSpace(name)] = index
	}
	var rows []Delivery
	for len(rows) < limit {
		record, readErr := reader.Read()
		if readErr == io.EOF {
			return rows, nil
		}
		if readErr != nil {
			return rows, fmt.Errorf("baris %d: %w", len(rows)+2, readErr)
		}
		var value = func(column string) string {
			var index, ok = indexes[column]
			if !ok || index >= len(record) {
				return "-"
			}
			return strings.TrimSpace(record[index])
		}
		rows = append(rows, Delivery{
			OrderID: value("Order_ID"), AgentAge: value("Agent_Age"),
			Area: value("Area"), DeliveryTime: value("Delivery_Time"),
		})
	}
	return rows, nil
}

func parseInputNumber(value string) (int, error) {
	var n, err = strconv.Atoi(value)
	if err != nil || n < 1 || n > 20 {
		return 0, fmt.Errorf("n harus bilangan bulat dari 1 sampai 20")
	}
	return n, nil
}
