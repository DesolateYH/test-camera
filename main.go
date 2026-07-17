package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"gocv.io/x/gocv"
	"net/http"
	"time"
)

func main() {
	webcam, err := gocv.VideoCaptureDevice(0)
	if err != nil {
		fmt.Print(">>> 打开摄像头失败！\n")
		return
	}
	window := gocv.NewWindow("Hello")
	img := gocv.NewMat()
	defer img.Close()

	for {
		time.Sleep(time.Second * 2)
		if ok := webcam.Read(&img); !ok {
			fmt.Printf("没有读取到图像！")
			return
		}
		if img.Empty() {
			fmt.Printf("空图像！")
			return
		}

		imgBytes, err := gocv.IMEncode(".jpg", img)
		if err != nil {
			fmt.Println("fail to encode image to jpg")
		}

		// 将字节数据转换为Base64编码的字符串
		base64String := base64.StdEncoding.EncodeToString(imgBytes.GetBytes())
		uploadPic(base64String)
		//gocv.IMWrite(beginTime+".jpg", img)

		// show the image in the window, and wait 1 millisecond
		window.IMShow(img)
		if window.WaitKey(1) >= 0 {
			break
		}
	}
}
func uploadPic(picBase64 string) {
	// 准备POST请求的URL和数据
	url := "http://hw.chinaqwe.top:7070/pic"
	data := []byte(fmt.Sprintf(`{"base_64": "%s"}`, picBase64))

	// 发送POST请求
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		fmt.Println("fail to request http client", err)
		return
	}
	defer resp.Body.Close()
}
