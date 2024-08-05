package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io/ioutil"
    "net/http"
    "os"
)

type SystemData struct {
    Msg            string `json:"msg"`
    PowerGoodCount int    `json:"powerGoodCount"`
    PowerGoodTime  int    `json:"powerGoodTime"`
    Rtc            string `json:"rtc"`
    Type           string `json:"type"`
    UpTime         int    `json:"upTime"`
}

func main() {
    // JSONファイルのパス
    filePath := "/root/src/system.json"

    // JSONファイルを読み込む
    jsonFile, err := os.Open(filePath)
    if err != nil {
        fmt.Printf("ファイルを開けませんでした: %v\n", err)
        return
    }
    defer jsonFile.Close()

    byteValue, err := ioutil.ReadAll(jsonFile)
    if err != nil {
        fmt.Printf("ファイルの読み込みに失敗しました: %v\n", err)
        return
    }

    // JSONデータを構造体にデコードする
    var systemData SystemData
    err = json.Unmarshal(byteValue, &systemData)
    if err != nil {
        fmt.Printf("JSONの解析に失敗しました: %v\n", err)
        return
    }

    // powerGoodCountの値を取得する
    powerGoodCount := systemData.PowerGoodCount

    // POSTデータを作成する
    postData := map[string]int{"powerGoodCount": powerGoodCount}
    jsonData, err := json.Marshal(postData)
    if err != nil {
        fmt.Printf("JSONデータの作成に失敗しました: %v\n", err)
        return
    }

    // HTTPリクエストを作成する
    req, err := http.NewRequest("POST", "https://mci-a.stk-aposa.com:10070/upload", bytes.NewBuffer(jsonData))
    if err != nil {
        fmt.Printf("リクエストの作成に失敗しました: %v\n", err)
        return
    }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer ABCDEFG")

    // HTTPリクエストを送信する
    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        fmt.Printf("HTTPリクエストの送信に失敗しました: %v\n", err)
        return
    }
    defer resp.Body.Close()

    // レスポンスを表示する
    body, err := ioutil.ReadAll(resp.Body)
    if err != nil {
        fmt.Printf("レスポンスの読み込みに失敗しました: %v\n", err)
        return
    }
    fmt.Printf("HTTPレスポンスステータス: %s\n", resp.Status)
    fmt.Printf("HTTPレスポンスボディ: %s\n", string(body))
}
