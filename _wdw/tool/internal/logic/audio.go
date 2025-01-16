package logic

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
)

func FindPrimaryAssociationAudio(route, file string) (find bool) {
	// 使用filepath.Glob查找匹配的文件
	matches, err := filepath.Glob(route + file)
	if err != nil {
		fmt.Println("查找文件时出错:", err)
		return
	}
	for _, match := range matches {
		if strings.HasSuffix(match, file) {
			find = true
		}
	}
	return
}

func GetFileCreatedTime(file *os.File) (creationTime time.Time) {
	// 获取文件句柄
	fileHandle := file.Fd()

	// 创建ByHandleFileInformation结构体
	bhi := &syscall.ByHandleFileInformation{}

	// 使用GetFileInformationByHandle函数获取文件信息
	err := syscall.GetFileInformationByHandle(syscall.Handle(fileHandle), bhi)
	if err != nil {
		return time.Time{}
	}

	// 转换创建时间为Go的时间格式
	creationTime = time.Unix(0, int64(bhi.CreationTime.Nanoseconds()))
	return
}

func FindAudioAndSpeak(route, Word string) {
	// 使用filepath.Glob模糊查找匹配的文件
	matches, err := filepath.Glob(route + Word + "-*.mp3")
	if err != nil {
		fmt.Println("查找文件时出错:", err)
		return
	}

	if Word == "cautious" {
		println()
	}

	// 选择读多个文件里的哪一个
	target := ""
	if len(matches) == 0 {
		println("没有相关音频文件,word=" + Word)
		return
	}
	t := time.Time{}
	for _, match := range matches {
		f, err := os.Open(match)
		if err != nil {
			log.Fatal(err)
			continue
		}
		defer f.Close()
		tNew := GetFileCreatedTime(f)
		if tNew.After(t) {
			t = tNew
			target = match
		}
	}
	// 打开MP3文件
	f, err := os.Open(target)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	// 解码MP3文件
	streamer, format, err := mp3.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	defer streamer.Close()

	// 初始化扬声器 format.SampleRate：这是一个beep.SampleRate类型的值，表示音频的采样率，即每秒的样本数。
	// 所以，format.SampleRate.N(time.Second/10)实际上是计算在十分之一秒内有多少个音频样本。这个值被用作speaker.Init函数的缓冲区大小参数，它决定了音频播放时的缓冲区大小。缓冲区大小影响音频播放的延迟和连续性：
	// 如果缓冲区太大，可能会导致播放延迟增加。如果缓冲区太小，可能会导致音频播放时出现间断或爆音。
	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))

	// 播放音频
	done := make(chan bool)
	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		done <- true
	})))
	<-done

}
