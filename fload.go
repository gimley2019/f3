package main

import (
	"fmt"
	"log"
	"mylib2"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func main() {

	fmt.Printf("Welcome to Ratio Load")
	stocks := GetAllStocks()
	periods := [4]string{"Q1", "Q2", "Q3", "Q4"}

	for _, symbol := range stocks {
		fmt.Printf("loading %v\n", symbol)
		var insertArray []interface{}
		for _, p := range periods {
			ratioRecs := mylib2.GetFinancialRatioHistoryForSymbol(symbol, p)
			for _, rec := range ratioRecs {
				filter := bson.D{{Key: "symbol", Value: symbol}, {Key: "datadate", Value: rec.DataDate}}
				if !mylib2.IsThereGeneric(filter, "finratios") {
					insertArray = append(insertArray, rec)
				}
			}
		}

		mylib2.InsertManyGeneric(insertArray, "finratios")
		fmt.Printf("Inserted %v records for %v\n", len(insertArray), symbol)
	}

}
func GetAllStocks() []string {
	dataDt, _ := time.Parse("2006-01-02", "2025-08-11")
	filter := bson.D{{Key: "datadate", Value: dataDt}}
	ok, symbols := mylib2.GetDistinctStrings2(filter, "underlyingsymbol", "options")
	if !ok {
		log.Fatal("Can't get symbol list from options")
	}
	return symbols
}
