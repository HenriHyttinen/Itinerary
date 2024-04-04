package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) != 3 || args[0] == "h" {
		fmt.Printf("itinerary usage: \n go run . ./input.txt ./output.txt ./airport-lookup.csv \n")
	} else {
		//get input, output , airport look up file path from the argument
		inputFileName := args[0]
		outputFileName := args[1]
		lookupFileName := args[2]
		//read input file
		inputContent, inputFileErr := ReadInputfile(inputFileName)
		if inputFileErr != nil {
			panic("Input not found")
		}
		//format input file, trim whitespaces
		inputContent = TrimVerticalWhiteSpace(inputContent)
		//read lookup file
		lookupData := CheckLookupFile(lookupFileName)
		//find the airport codes in input file content
		inputIATAairportCodes, inputICAOairportCodes := ExtractAirportCodes(inputContent)
		//replace airport codes with airport names by looping through csv data table line by line
		const greenTextUnderline = "\033[32;49;4m"
		const redTextBold = "\033[0;31m \033[1m"
		const colorNone = "\033[0m"
		extraContent := inputContent
		for _, IATAcode := range inputIATAairportCodes {
			checkSequence := IATAcode[1:]
			isFound := false

			for _, row := range lookupData {
				//check for city encoding mark
				replacingValue := row["name"]
				if IATAcode[0:1] == "*" {
					checkSequence = IATAcode[2:]
					replacingValue = row["municipality"]
				}
				if checkSequence == row["iata_code"] {
					inputContent = strings.ReplaceAll(inputContent, IATAcode, replacingValue)
					extraContent = strings.ReplaceAll(extraContent, IATAcode, greenTextUnderline+replacingValue+colorNone)
					isFound = true
				}
			}
			if !isFound {
				fmt.Printf("This airport code is not found in the lookup file:%v %v %v\n", redTextBold, IATAcode, colorNone)
			}
		}

		for _, ICAOcode := range inputICAOairportCodes {
			checkSequence := ICAOcode[2:]
			isFound := false
			for _, row := range lookupData {

				replacingValue := row["name"]
				if ICAOcode[0:1] == "*" {
					checkSequence = ICAOcode[3:]
					replacingValue = row["municipality"]
				}
				if checkSequence == row["icao_code"] {
					inputContent = strings.ReplaceAll(inputContent, ICAOcode, replacingValue)
					extraContent = strings.ReplaceAll(extraContent, ICAOcode, greenTextUnderline+replacingValue+colorNone)
					isFound = true
				}
			}
			if !isFound {
				fmt.Printf("This airport code is not found in the lookup file:%v %v %v \n", redTextBold, ICAOcode, colorNone)
			}
		}
		//dates and times
		//find the dates and times strings in the input file
		datesAndTimes := FindISO8601(inputContent)
		for _, date := range datesAndTimes {
			inputContent = strings.ReplaceAll(inputContent, date, ConvertISO8601(date, false))
			extraContent = strings.ReplaceAll(extraContent, date, ConvertISO8601(date, true))
		}
		//write to output file
		WriteOutputFile(outputFileName, inputContent)
		//EXTRA
		//output to command line
		fmt.Fprintf(os.Stdout, "%s\n", extraContent)

	}
}
