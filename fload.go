package main

import (
	"flag"
	"fmt"
	"log"
	"mylib2"

	"go.mongodb.org/mongo-driver/bson"
)

func main() {

	fmt.Printf("Welcome to Ratio Load")
	envFlag := flag.String("env", "DEV", "Environment: dev or prod")
	scopeFlag := flag.String("scope", "ALL", "Scope has the API to be called. Default is ALL. Other Values are: RATIOS, INCOME, BALANCE.. ETC. ")

	flag.Parse()
	mylib2.InitDB(*envFlag)

	stocks := GetAllStocks()
	periods := [4]string{"Q1", "Q2", "Q3", "Q4"}

	for _, symbol := range stocks {
		if *scopeFlag == "RATIOS" || *scopeFlag == "ALL" {
			GetRatiosForSymbol(symbol, periods)
		}
		if *scopeFlag == "INCOME" || *scopeFlag == "ALL" {
			GetIncomeStatementsForSymbol(symbol, periods)
		}
	}

}
func GetIncomeStatementsForSymbol(symbol string, periods [4]string) {
	fmt.Printf("loading income for %v\n", symbol)
	var insertArray []interface{}

	for _, p := range periods {
		incomeRecs := mylib2.GetIncomeStatementHistoryForSymbol(symbol, p)
		for _, rec := range incomeRecs {
			filter := bson.D{{Key: "symbol", Value: symbol}, {Key: "datadate", Value: rec.DataDate}}
			if !mylib2.IsThereGeneric(filter, "incomestatements") {
				insertArray = append(insertArray, rec)
			}
		}
	}
	if len(insertArray) > 0 {
		mylib2.InsertManyGeneric(insertArray, "incomestatements")
		fmt.Printf("Inserted %v records for %v\n", len(insertArray), symbol)
	}

}
func GetRatiosForSymbol(symbol string, periods [4]string) {
	fmt.Printf("loading ratios for %v\n", symbol)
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
	if len(insertArray) > 0 {
		mylib2.InsertManyGeneric(insertArray, "finratios")
		fmt.Printf("Inserted %v records for %v\n", len(insertArray), symbol)
	}
}
func GetAllStocks() []string {
	dataDt, _ := mylib2.FindMaxDateOptions()
	//dataDt, _ := time.Parse("2006-01-02", "2026-01-02")
	filter := bson.D{{Key: "datadate", Value: dataDt}}
	ok, symbols := mylib2.GetDistinctStrings2(filter, "underlyingsymbol", "options")
	if !ok {
		log.Fatal("Can't get symbol list from options")
	}
	return symbols
}
