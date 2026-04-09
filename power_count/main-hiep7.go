package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"time"
)

const (
	systemFilePath = "/root/src/system.json"
	stateFilePath  = "/root/src2/powercount_state.json"
	uploadURL      = "http://115.78.227.83:10070/upload"
	deviceName     = "APOSA3"
	authToken      = "Bearer ABCDEFGH"

	// boot mới thì uptime thường nhỏ
	bootWindowSeconds = 1200
)

type SystemData struct {
	Msg            string `json:"msg"`
	PowerGoodCount int    `json:"powerGoodCount"`
	PowerGoodTime  int    `json:"powerGoodTime"`
	Rtc            string `json:"rtc"`
	Type           string `json:"type"`
	UpTime         int    `json:"upTime"`
}

type CountState struct {
	LastRawCount     int   `json:"lastRawCount"`
	LastUpTime       int   `json:"lastUpTime"`
	AccumulatedCount int   `json:"accumulatedCount"`
	LastUpdatedUnix  int64 `json:"lastUpdatedUnix"`
	DirtyRunning     bool  `json:"dirtyRunning"`
}

func readSystemData(path string) (SystemData, error) {
	var data SystemData

	fileData, err := ioutil.ReadFile(path)
	if err != nil {
		return data, err
	}

	err = json.Unmarshal(fileData, &data)
	if err != nil {
		return data, err
	}

	return data, nil
}

func loadState(path string) (CountState, error) {
	var state CountState

	data, err := ioutil.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return CountState{}, nil
		}
		return state, err
	}

	if len(bytes.TrimSpace(data)) == 0 {
		return CountState{}, nil
	}

	err = json.Unmarshal(data, &state)
	if err != nil {
		return state, err
	}

	return state, nil
}

func saveState(path string, state CountState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(path, data, 0644)
}

/*
Logic mới:

1. first_run
   - lấy raw hiện tại làm total ban đầu

2. normal_increase
   - raw tăng bình thường => cộng delta

3. counter_reset
   - raw giảm => upstream reset => cộng raw

4. reboot_detected_same_raw
   - raw không đổi, nhưng uptime giảm mạnh => đã reboot
   - nếu trước đó dirtyRunning=true => cộng bù 1

5. reboot_detected_with_reset
   - raw giảm + uptime giảm => reboot/reset rõ ràng
   - cộng theo reset, rồi cộng bù 1 nếu dirtyRunning=true
*/
func calculateAccumulatedCount(prev CountState, current SystemData) (CountState, string) {
	newState := prev
	raw := current.PowerGoodCount
	uptime := current.UpTime
	reason := "no_change"

	if prev.LastUpdatedUnix == 0 {
		newState.LastRawCount = raw
		newState.LastUpTime = uptime
		newState.AccumulatedCount = raw
		newState.LastUpdatedUnix = time.Now().Unix()
		newState.DirtyRunning = true
		return newState, "first_run"
	}

	rebootDetected := false
	if prev.LastUpTime > 0 && uptime > 0 && uptime < prev.LastUpTime && uptime <= bootWindowSeconds {
		rebootDetected = true
	}

	if raw > prev.LastRawCount {
		newState.AccumulatedCount += (raw - prev.LastRawCount)
		reason = "normal_increase"

	} else if raw < prev.LastRawCount {
		// Counter upstream reset sau reboot / mất điện toàn phần
		// Chỉ cộng raw thôi, KHÔNG cộng thêm bonus nữa
		newState.AccumulatedCount += raw
		reason = "counter_reset"

	} else {
		// raw == prev.LastRawCount
		// Chỉ trong case này mới cộng bù nếu phát hiện reboot đột ngột
		if rebootDetected && prev.DirtyRunning {
			newState.AccumulatedCount += 1
			reason = "reboot_detected_same_raw"
		}
	}

	newState.LastRawCount = raw
	newState.LastUpTime = uptime
	newState.LastUpdatedUnix = time.Now().Unix()
	newState.DirtyRunning = true

	return newState, reason
}

func uploadPowerCount(totalCount int) error {
	postData := map[string]interface{}{
		"powerGoodCount": totalCount,
		"name":           deviceName,
	}

	jsonData, err := json.Marshal(postData)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", uploadURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authToken)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	fmt.Printf("HTTPレスポンスステータス: %s\n", resp.Status)
	fmt.Printf("HTTPレスポンスボディ: %s\n", string(body))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("server error: %s", resp.Status)
	}

	return nil
}

func main() {
	systemData, err := readSystemData(systemFilePath)
	if err != nil {
		fmt.Printf("system.json read error: %v\n", err)
		return
	}

	state, err := loadState(stateFilePath)
	if err != nil {
		fmt.Printf("state load error: %v\n", err)
		return
	}

	newState, reason := calculateAccumulatedCount(state, systemData)

	err = saveState(stateFilePath, newState)
	if err != nil {
		fmt.Printf("state save error: %v\n", err)
		return
	}

	fmt.Println("===== POWER COUNT DEBUG =====")
	fmt.Printf("Raw PowerGoodCount       : %d\n", systemData.PowerGoodCount)
	fmt.Printf("Previous Raw Count       : %d\n", state.LastRawCount)
	fmt.Printf("Current UpTime           : %d\n", systemData.UpTime)
	fmt.Printf("Previous UpTime          : %d\n", state.LastUpTime)
	fmt.Printf("Accumulated Total Count  : %d\n", newState.AccumulatedCount)
	fmt.Printf("Reason                   : %s\n", reason)
	fmt.Printf("DirtyRunning Prev        : %v\n", state.DirtyRunning)
	fmt.Printf("DirtyRunning New         : %v\n", newState.DirtyRunning)
	fmt.Printf("RTC                      : %s\n", systemData.Rtc)
	fmt.Printf("Type                     : %s\n", systemData.Type)

	err = uploadPowerCount(newState.AccumulatedCount)
	if err != nil {
		fmt.Printf("upload error: %v\n", err)
		return
	}

	fmt.Println("DONE")
}
