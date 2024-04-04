# Itinenary Tool
This program gets airport codes and dates and outputs them to a file in a more user-friendly way. It also shows the output in screen with formatting.

Run the program:
go run . ./input.txt ./output.txt ./airport-lookup.csv

## Features:
- Airport names changing
- Dates and times formatting
- Whitespaces trimming
- Error Handling

### Some extras for features:
- This code formats Airport names, city names, dates and times in colours, bold text and underlines times.
- The program supports dynamic order of airport lookup columns, meaning it will continue to function even if the order of the columns changes.
- When preceded by a * symbol, airport codes are translated into city names. For example, *#LHR would be converted to "London".