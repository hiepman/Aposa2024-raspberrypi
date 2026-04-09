package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

func dirwalk(dir string, target_name []string) []string {
	files, err := ioutil.ReadDir(dir)
	if err != nil {
		panic(err)
	}
	var paths2 []string
	for _, file := range files {
		if file.IsDir() {
			paths2 = append(paths2, dirwalk(filepath.Join(dir, file.Name()), target_name)...)
			continue
		}
		for _, tn := range target_name {
			if strings.HasPrefix(file.Name(), tn) {
				paths2 = append(paths2, filepath.Join(dir, file.Name()))
			}
		}
	}
	return paths2
}

func do_copy(sourceFile string, destinationFile string, src string) {
	input, err := ioutil.ReadFile(sourceFile)
	if err != nil {
		fmt.Println(err)
		return
	}
	err = ioutil.WriteFile(destinationFile, input, 0644)
	if err != nil {
		fmt.Println("Error creating", destinationFile)
		fmt.Println(err)
		return
	}
	//	else {
	//	    if err2 := os.Remove(src); err2 != nil {
	//	        fmt.Println(err2)
	//	        return
	//	    }
	//	}
}

func Chunks(l []string, n int) chan []string {
	ch := make(chan []string)

	go func() {
		for i := 0; i < len(l); i += n {
			from_idx := i
			to_idx := i + n
			if to_idx > len(l) {
				to_idx = len(l)
			}
			ch <- l[from_idx:to_idx]
		}
		close(ch)
	}()
	return ch
}

func write_file(paths []string, target_name string, url string) []string {
	target_name2 := []string{"taiwan", "japan"}
	file_read, err := os.OpenFile(target_name, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fatal: error: %s", err.Error())
	}
	defer file_read.Close()

	lines := []string{}
	scanner := bufio.NewScanner(file_read)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if serr := scanner.Err(); serr != nil {
		fmt.Println("failed scan")
		fmt.Fprintf(os.Stderr, "fatal: error: %s", err.Error())
	}
	set := make(map[string]bool)
	for _, v := range lines {
		set[v] = true
		//fmt.Println(v)
	}
	paths3 := []string{}
	for _, v := range paths {
		if set[v] != true {
			paths3 = append(paths3, v)
		}
	}
	size := 1000
	for l := range Chunks(paths3, size) {
		for _, v := range l {
			for _, tn := range target_name2 {
				if strings.Contains(v, tn) == true {
					ret, _ := file_upload(v, tn, url)
					if ret == 0 {
						fmt.Fprintln(file_read, v)
						if err2 := os.Remove(v); err2 != nil {
							fmt.Println(err2)
						}
					}
				}
			}
		}
		break
	}
	return paths3
}

var client = &http.Client{}

func file_upload(file_path string, target_name string, url string) (int, error) {
	token := "ABCDEFGH"// "SugiharaAoyamaKanekoAposa2"
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	f, err := os.Open(file_path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fatal: error: %s", err.Error())
	}
	defer f.Close()
	fw, err := w.CreateFormFile("file", file_path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fatal: error: %s", err.Error())
	}
	_, err = io.Copy(fw, f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fatal: error: %s", err.Error())
	}
	w.Close()
	//    req, err := http.NewRequest("POST", "http://34.84.232.108:10080/upload/" + target_name, &buf)
	//    req, err := http.NewRequest("POST", "https://stk-aposa.com:10090/upload/" + target_name, &buf)
	//req, err := http.NewRequest("POST", "https://taiwan.dockern.com:10090/upload/"+target_name, &buf)
	req, err := http.NewRequest("POST", url +"/upload/" + target_name, &buf)    //("POST", url+":10090/upload/"+target_name, &buf)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fatal: error: %s", err.Error())
	}
	//req.Header.Set("Authorization", "Bearer Aposa2")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", w.FormDataContentType())

	fmt.Println("uploading.....to", url)
	fmt.Println("target_name = " + target_name)
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+")
		fmt.Println("failed  upload data to", url)
		fmt.Fprintf(os.Stderr, "fatal: error: %s", err.Error())
		fmt.Println("-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+")
		return 1, nil
	}
	fmt.Println(resp)
	fmt.Println("success.")
	defer resp.Body.Close()
	return 0, nil
}

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
		os.Exit(1)
	}
	var source_dirname string = os.Getenv("SOURCE_DIRNAME")
	var dest_dirname string = os.Getenv("DEST_DIRNAME")
	var upload_url string = os.Getenv("TARGET_URL")
	//    var source_dirname string = "C:\\AposaUploadSystem\\Data\\CollectedData"
	//    var dest_dirname string = "C:\\AposaUploadSystem\\Data\\UploadedData"
	//var source_dirname string = "/root/src2"
	//var dest_dirname string = "/root/dst"
	target_name := []string{"taiwan", "japan"}
	//    var copy_list string = source_dirname + "\\" + "copy_list.txt"
	var copy_list string = source_dirname + "/" + "copy_list.txt"

	for {

		file_read, err := os.OpenFile(copy_list, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fatal: error: %s", err.Error())
		}
		defer file_read.Close()

		lines := []string{}
		scanner := bufio.NewScanner(file_read)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
		if serr := scanner.Err(); serr != nil {
			fmt.Println("failed scan")
			fmt.Fprintf(os.Stderr, "fatal: error: %s", err.Error())
		}
		set := make(map[string]bool)
		for _, v := range lines {
			set[v] = true
			//            fmt.Println(v)
		}

		upload_files := dirwalk(source_dirname, target_name)

		paths3 := []string{}
		for _, v := range upload_files {
			if set[v] != true {
				paths3 = append(paths3, v)
			}
		}

		for _, file := range paths3 {
			fmt.Fprintln(file_read, file)
			//            fmt.Println(file)
			//            fmt.Println(filepath.Base(file))
			//            do_copy(file, dest_dirname + "\\" + filepath.Base(file), source_dirname + "\\" + filepath.Base(file))
			do_copy(file, dest_dirname+"/"+filepath.Base(file), source_dirname+"/"+filepath.Base(file))
		}

		//        write_file(upload_files, source_dirname + "\\" + "copied_list.txt")
		write_file(upload_files, source_dirname+"/"+"2021v1_DataLogger_list.txt", upload_url)

		time.Sleep(time.Second * 5)
	}

}
