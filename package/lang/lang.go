package lang

import (
	"encoding/json"
	"fmt"
	"os"
	"sqas/frontend/config"
	"sqas/package/helpers"
	"sqas/package/log"
	"sqas/package/models"
	"strings"
)

var langContextResolver func() string

func SetLangContextResolver(fn func() string) {
	langContextResolver = fn
}

type JSONData map[string]interface{}

var enData map[string]JSONData
var swData map[string]JSONData

func init() {
	var enFileNames []string
	wdENPath, err := config.LangEnDir()
	if err != nil {
		panic(err)
	}

	// Open the directory
	enDir, err := os.Open(wdENPath)
	if err != nil {
		panic(err)
	}
	defer enDir.Close()

	// Read the directory entries
	enFileInfos, err := enDir.Readdir(-1)
	if err != nil {
		panic(err)
	}

	// Loop through each file info and extract the file names
	for _, enfileInfo := range enFileInfos {
		if enfileInfo.Mode().IsRegular() {
			enFileNames = append(enFileNames, wdENPath+enfileInfo.Name())
		}
	}

	enData = make(map[string]JSONData)

	for _, enfile := range enFileNames {

		jsonData, err := os.ReadFile(enfile)
		if err != nil {
			panic(err)
		}

		var enjsonMap JSONData
		if err := json.Unmarshal(jsonData, &enjsonMap); err != nil {
			panic(err)
		}

		enData[enfile] = enjsonMap
	}

	var swFileNames []string
	wdSWPath, err := config.LangSwDir()
	if err != nil {
		panic(err)
	}

	// Open the directory
	swDir, err := os.Open(wdSWPath)
	if err != nil {
		panic(err)
	}
	defer swDir.Close()

	// Read the directory entries
	swFileInfos, err := swDir.Readdir(-1)
	if err != nil {
		panic(err)
	}

	// Loop through each file info and extract the file names
	for _, swFileInfo := range swFileInfos {
		if swFileInfo.Mode().IsRegular() {
			swFileNames = append(swFileNames, wdSWPath+swFileInfo.Name())
		}
	}

	swData = make(map[string]JSONData)

	for _, swfile := range swFileNames {
		swjsonData, err := os.ReadFile(swfile)
		if err != nil {
			panic(err)
		}

		var swjsonMap JSONData
		if err := json.Unmarshal(swjsonData, &swjsonMap); err != nil {
			panic(err)
		}

		swData[swfile] = swjsonMap
	}
}

func Trans(message string) string {
	email := ""
	if langContextResolver != nil {
		email = langContextResolver()
	}
	langKey := helpers.GetLangKey(email)
	defaultLang := "EN" // fallback

	if val, found := helpers.GetCache(langKey); found {
		if s, ok := val.(*models.Lang); ok && s != nil {
			defaultLang = s.Lang
		}
	}

	var path string
	if defaultLang == "EN" {
		path, _ = config.LangEnDir()
	} else {
		path, _ = config.LangSwDir()
	}

	parts := strings.Split(message, ".")
	if len(parts) != 2 {
		log.Error("Invalid text format. Expected format: 'model.key'")
		return ""
	}

	model := parts[0]
	key := parts[1]

	path = path + model + ".json"
	value, err := getValue(path, key, defaultLang)
	if err != nil {
		log.Errorf("error getting value  %v.json key %v, %v", model, key, err)
		return ""
	}

	return value
}

func getValue(filename, key string, lang string) (string, error) {

	if lang == "SW" {
		jsonData, ok := swData[filename]
		if !ok {
			return "", fmt.Errorf("filename not found: %s", filename)
		}

		value, ok := jsonData[key]
		if !ok {
			return "", fmt.Errorf("key not found in %s: %s", filename, key)
		}
		return value.(string), nil
	} else {
		jsonData, ok := enData[filename]
		if !ok {
			return "", fmt.Errorf("filename not found: %s", filename)
		}

		value, ok := jsonData[key]
		if !ok {

			return "", fmt.Errorf("key not found in %s: %s", filename, key)
		}
		return value.(string), nil
	}
}
