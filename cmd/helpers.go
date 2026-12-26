package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	supabase "github.com/supabase-community/storage-go"
)

func (app *Application) Bighelper(Image []byte) ([]byte, error) {

	encoding, err := app.ReadFileAndEncode(Image)
	if err != nil {
		app.log.Info("error at reaing an encoding", "err", err)
		return nil, err
	}
	//as documented by jina api
	RequestUrl := "https://api.jina.ai/v1/embeddings"
	str := fmt.Sprintf(`{
	"embedding_type": "float",
	"input": [
		{ "image": "%s" }
	],
	"model": "jina-clip-v2",
	"normalized": true,
	"truncate": false
}`, encoding)
	payLoad := strings.NewReader(str)
	//Making the request to jina api with post , the url
	//and payload(which contains the base64 encoding)
	//of the image
	req, _ := http.NewRequest(http.MethodPost, RequestUrl, payLoad)
	req.Header.Add("Content-Type", "application/json")
	api_key := os.Getenv("Jina_Api_Key")
	ReqHeaderKey := fmt.Sprintf("Bearer %s", api_key)
	req.Header.Add("Authorization", ReqHeaderKey)

	//Getting the response back from req which
	//includes embeddings
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Print("error on htp client   ", err)
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Print("error at io.read", body, err)
		return nil, err
	}

	return body, nil
}

// Function for reading files and encoding
func (app *Application) ReadFileAndEncode(file []byte) (string, error) {

	//encoding the data in content variable into base64
	encoding := base64.StdEncoding.EncodeToString(file)

	return encoding, nil
}

func StorageClient() *supabase.Client {
	envkey := os.Getenv("supabase_pin_key")

	sbp := supabase.NewClient(os.Getenv("supabasestorageurl1"), envkey, nil)
	return sbp
}

// Uploading files to the supabase
// storage and returning the error
func (app *Application) UploadFiles(file []byte, name string) {

	result, err := app.storageclient.UploadFile("newb", name, bytes.NewReader(file))
	if err != nil {
		app.log.Info("error at uploading", "err", err)
		result.Error = string(err.Error())
		return
	}

	fmt.Print("\n error")
	app.log.Info("results : ", "result", result)

}

// ------------> Struct to load the data from jina api
type BigData struct {
	Data []NData `json:"data"`
}

type NData struct {
	Embeddings []float32 `json:"embedding"`
	Index      int       `json:"index"`
}

func (app *Application) GiveEmbeddings(data []byte) ([]float32, error) {
	var bd BigData
	err := json.Unmarshal(data, &bd)
	if err != nil {
		app.log.Info("error at unmarshling json", "err", err)
		return nil, err
	}
	if bd.Data == nil {
		return nil, errors.New("empty zero")
	}
	return bd.Data[0].Embeddings, nil
}

// =========================Logging Jina Vectors =========
// func (app *Application) LogJson(vals []byte) {

// 	var bd BigData

// 	err := json.Unmarshal(vals, &bd)
// 	if err != nil {
// 		fmt.Print("log error ", err)

// 		return
// 	}
// 	fmt.Printf("\n data here -> %v \n %v \n %v \n", bd.Data[0].Index, len(bd.Data[0].Embeddings), bd.Data[0].Embeddings[3])
// }
