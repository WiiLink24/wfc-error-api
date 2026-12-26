package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/logrusorgru/aurora/v4"
)

var (
	errorCodes []ErrorCode
)

func checkError(err error) {
	if err != nil {
		log.Fatalf("WiiLink WFC Error API has encountered an error! Reason: %v\n", err)
	}
}

func lookupCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	errorCode := r.URL.Query().Get("code")
	if errorCode == "" {
		w.WriteHeader(http.StatusBadRequest)
		res := [1]ErrorResponse{{
			Error:    errorCode,
			Found:    0,
			InfoList: []ErrorInfo{},
		}}

		err := json.NewEncoder(w).Encode(res)
		if err != nil {
			log.Printf("error encoding response: %s", err)
		}
		return
	}
	errorCodeRunes := []rune(errorCode)

	var matchingCodes []ErrorCode

	for _, codeInfo := range errorCodes {
		matches, err := regexp.MatchString("^"+codeInfo.Regex+"$", errorCode)
		checkError(err)

		if matches {
			// Replace placeholder characters
			cardRunes := []rune(codeInfo.Card)
			for index, character := range cardRunes {
				if character == '?' {
					cardRunes[index] = errorCodeRunes[index]
				}
			}
			codeInfo.Card = string(cardRunes)

			matchingCodes = append(matchingCodes, codeInfo)
		}
	}

	if len(matchingCodes) == 0 {
		res := [1]ErrorResponse{{
			Error:    errorCode,
			Found:    0,
			InfoList: []ErrorInfo{},
		}}

		err := json.NewEncoder(w).Encode(res)
		if err != nil {
			log.Printf("error encoding response: %s", err)
		}
		return
	}

	var codeInfoList []ErrorInfo

	for _, codeInfo := range matchingCodes {
		xCount := strings.Count(codeInfo.Card, "x")

		var itemType string

		switch {
		case xCount >= 4:
			itemType = "Class"
		case xCount >= 3:
			itemType = "Section"
		case xCount >= 1:
			itemType = "Group"
		default:
			itemType = "Error"
		}

		if itemType == "Error" && len(codeInfo.Description) != 0 {
			codeInfoList = append(codeInfoList, ErrorInfo{
				Type: "Error",
				Name: codeInfo.Card,
				Info: strings.Join(codeInfo.Description, "\n"),
			})
		} else {
			codeInfoList = append(codeInfoList, ErrorInfo{
				Type: itemType,
				Name: codeInfo.Card,
				Info: codeInfo.Comment,
			})
		}
	}

	res := [1]ErrorResponse{{
		Error:    errorCode,
		Found:    1,
		InfoList: codeInfoList,
	}}

	err := json.NewEncoder(w).Encode(res)
	if err != nil {
		log.Printf("error encoding response: %s", err)
	}
}

func main() {
	// Load the config
	rawConfig, err := os.ReadFile("./config.xml")
	checkError(err)

	config := &Config{}
	err = xml.Unmarshal(rawConfig, config)
	checkError(err)

	rawCodes, err := os.ReadFile("./error_codes.json")
	checkError(err)

	err = json.Unmarshal(rawCodes, &errorCodes)
	checkError(err)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, config.RedirectAddress, http.StatusPermanentRedirect)
	})
	http.HandleFunc("/error", lookupCode)

	fmt.Printf("Starting HTTP connection (%s)...\n%s\n", aurora.Yellow(config.APIAddress), aurora.Green("WiiLink WFC Error API is up!"))
	log.Fatal(http.ListenAndServe(config.APIAddress, nil))
}
