package main

import (
	"bufio"
	"os"
    "io"
)

func WriteOutputFile(fileName string, content string) error {
	//open the file for writing operation
	file, _ := os.Create(fileName)
	//delay the closure of the file until return
	defer file.Close()
	writer := bufio.NewWriter(file)
	_, e := writer.WriteString(content)
	if e != nil {
		return e
	}
	//use Flush() to ensure all buffered operations have been applied to the writer
	writer.Flush()
	return nil
}

func ReadInputfile(fileName string) (string, error){
	file, err := os.Open(fileName)
	if err!= nil {
		return "", err
	}
	defer file.Close()

	 content,err := io.ReadAll(file)
	 if err != nil {
		return "",err
	 }
	 return string(content), nil
}