package main

import (
	"encoding/csv"
	"os"
	"regexp"
	"strings"
	"time"
)

// Function to extract airport codes (IATA or ICAO format) from a given string
// Funktio lentokenttäkoodien (IATA tai ICAO -muodossa) poimimiseksi annetusta merkkijonosta
func ExtractAirportCodes(input string) ([]string,[]string) {
	// Define regular expression pattern to match IATA and ICAO airport codes
	pattern := regexp.MustCompile(`(\*?)(#([A-Z]{3})|##([A-Z]{4}))`)


	// Find all matches of the pattern in the input string, make sure the icao and iata don't overlap
	matches := pattern.FindAllString(input, -1)

	var IATAairportCodes []string
	var ICAOairportCodes []string

	// Iterate over matches and extract airport codes
	for _, match := range matches {
		checkSequence:=match[0:2]
		if match[0:1]== "*" {
			checkSequence = match[1:3]
		}
		if checkSequence == "##" {
			ICAOairportCodes = append(ICAOairportCodes, match)
		} else {
			IATAairportCodes = append(IATAairportCodes, match)
		}
	}
	return IATAairportCodes,ICAOairportCodes
}
func CheckLookupFile(filename string) (returnMap []map[string]string) {
	lookupFile, lookupFileErr := os.Open(filename)
		if lookupFileErr !=nil {
			panic("Airport lookup not found.")
		}
		defer lookupFile.Close()
		//read csv data
		reader:=csv.NewReader(lookupFile)
		reader.FieldsPerRecord = 6
		csvData, csvErr := reader.ReadAll()
		if csvErr != nil {
			panic("Airport lookup malformed")
		}
	//check the csv data for empty values
		for _, row := range csvData {
			for _, column := range row {
				if column == "" {
					panic("Airport lookup malformed")
				}
			}
		}
		//convert raw csv data to array of maps for dynamic lookup
		header := []string{}
		for lineNum, record := range csvData {
      // for first row, build the header slice
      if lineNum == 0 {
        for i := 0; i < len(record); i++ {
          header = append(header, strings.TrimSpace(record[i]))
        }
      } else {
        // for each cell, map[string]string k=header v=value
        line := map[string]string{}
        for i := 0; i < len(record); i++ {
            line[header[i]] = record[i]
        }
        returnMap = append(returnMap, line)
      }
    }
		return
}

//find date strings in the input file
func FindISO8601(input string) []string {
    iso8601Regex := `(?:D|T24|T12)\(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(?:\:\d{2})?(?:Z|[-+]\d{2}:\d{2})\)`
    re := regexp.MustCompile(iso8601Regex)
    matches := re.FindAllString(input, -1)
    return matches
}

//convert ISO 8601 format to human-readable form
func ConvertISO8601(isoStr string, isExtra bool) string {

	const colorNone = "\033[0m"
	const blackTextWhiteBgBold = "\033[30;47;4;1m"
	const blackTextMagentaBg =  "\033[30;45m"

  parts := strings.Split(isoStr, "(")
  if len(parts) != 2 {
  	return isoStr // Malformed input, return unchanged
  }
  format := parts[0]
  dateTimeStr := strings.TrimRight(parts[1], ")")
	//add second value to the string to conform with rfc3339 format
	dateTimeStr = dateTimeStr[:16]+":00"+dateTimeStr[16:]
  dateTime, err := time.Parse(time.RFC3339, dateTimeStr)
  if err != nil {
    return isoStr // Malformed date, return unchanged
  }
  
	switch format {
    case "D":
			if !isExtra {
      	return dateTime.Format("02 Jan 2006")
			} else {
				return blackTextWhiteBgBold+dateTime.Format("02 Jan 2006")+ colorNone
			}
    case "T12":
      offset := dateTime.Format("-07:00")
      if offset == "-00:00" {
          offset = "(+00:00)"
      }
			if !isExtra {
				return dateTime.Format("03:04PM ") + "("+offset+")"
			} else {
				return blackTextWhiteBgBold + dateTime.Format("03:04PM ") + blackTextMagentaBg + "("+offset+")" + colorNone
			}
    case "T24":
      offset := dateTime.Format("-07:00")
      if offset == "-00:00" {
        offset = "(+00:00)"
      }
			if !isExtra {
				return dateTime.Format("15:04 ") + "("+offset+")"
			} else {
				return blackTextWhiteBgBold + dateTime.Format("15:04 ") + blackTextMagentaBg + "("+offset+")" + colorNone
			}
    default:
      return isoStr // Invalid format, return unchanged
    }
}

func TrimVerticalWhiteSpace(input string) string {
	// replace line break with \n
	lineBreakPattern := regexp.MustCompile(`[\v\f\r]`)
	input = lineBreakPattern.ReplaceAllString(input, "\n")

	// remove consecutive blank lines
	re := regexp.MustCompile(`\n{3,}`)
	input = re.ReplaceAllString(input, "\n\n")
/*
	// remove leading and trailing whitespace
	input = strings.TrimSpace(input)

	// add one blank line between the text
	input = strings.Join(strings.Split(input, "\n"), "\n\n")

	// add blank lines between the printed results
	input = strings.ReplaceAll(input, "\n", "\n\n")
*/
	return input
}