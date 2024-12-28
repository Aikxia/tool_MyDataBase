package main

import (
	"context"
	"fmt"

	// "tool/internal/dao"
	// "tool/internal/model/entity"
	"tool/internal/dao"
	"tool/internal/model/do"
	"tool/internal/model/entity"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/v2/util/grand"

	// golang_tts "github.com/zhaopuyang/golang-tts"

	htgotts "github.com/hegedustibor/htgo-tts"
	handlers "github.com/hegedustibor/htgo-tts/handlers"
	voices "github.com/hegedustibor/htgo-tts/voices"

	"tool/internal/logic"
)

//Google TTS API  收费不贵
/*
		 // 创建 TTS 客户端
	    client, err := texttospeech.NewClient(ctx, option.WithAPIKey("YOUR_GOOGLE_API_KEY"))
	    if err != nil {
	        log.Fatalf("Failed to create TTS client: %v", err)
	    }
	    defer client.Close()

	    // 配置合成请求
	    req := &texttospeech.SynthesizeSpeechRequest{
	        Input: &texttospeech.SynthesisInput{
	            InputSource: &texttospeech.SynthesisInput_Text{Text: "Hello, how are you?"},
	        },
	        Voice: &texttospeech.VoiceSelectionParams{
	            LanguageCode: "en-US",
	            SsmlGender:   texttospeech.SsmlVoiceGender_FEMALE,
	        },
	        AudioConfig: &texttospeech.AudioConfig{
	            AudioEncoding: texttospeech.AudioEncoding_MP3,
	        },
	    }

	    // 合成语音
	    resp, err := client.SynthesizeSpeech(ctx, req)
	    if err != nil {
	        log.Fatalf("Failed to synthesize speech: %v", err)
	    }

	    // 输出音频到标准输出
	    // 这里你可以使用库将其直接播放，而不是保存为文件。
	    fmt.Printf("Audio content length: %v bytes.\n", len(resp.AudioContent))
*/

func main() {
	ctx := context.Background()
	frq := 8000                                               //大于改频率的不听写
	before3days := gtime.Now().AddDate(0, 0, -7).StartOfDay() //目前听写前三天的
	type Dictation struct {
		EngStardicts []entity.EngStardict
		Heared       bool
	}
	markedkDaysWords := make(map[string]*Dictation)
	randMap := make(map[int]string)
	all := []entity.EngStardict{}
	dao.EngStardict.Ctx(ctx).WhereGT(dao.EngStardict.Columns().Mark, before3days).WhereLT(dao.EngStardict.Columns().Frq, frq+1).
		WhereGT(dao.EngStardict.Columns().Frq, 0).
		WhereNotNull(dao.EngStardict.Columns().PrimaryAssociation).
		WhereNull(dao.EngStardict.Columns().NeedntDictation).Order().Scan(&all)
	i := 0
	for _, v := range all { //按照意群整理词汇
		if v.SenseGroup == "" && v.SenseGroup1 == "" && v.SenseGroup2 == "" {
			markedkDaysWords[v.Word] = &Dictation{EngStardicts: []entity.EngStardict{v}} //未分配意群的词本身就作为map的key
			randMap[i] = v.Word
			i++
		} else {
			key := v.SenseGroup + v.SenseGroup1 + v.SenseGroup2
			if v1, ok := markedkDaysWords[key]; ok {
				v1.EngStardicts = append(v1.EngStardicts, v)
			} else {
				markedkDaysWords[key] = &Dictation{EngStardicts: []entity.EngStardict{v}}
				randMap[i] = key
				i++
			}
		}
	}
	len1, errResult, rightResult, HearedCount, errInput, rightInput := len(randMap), "", "", 0, 0, 0
	speech := htgotts.Speech{Folder: "audio", Language: voices.EnglishUK, Handler: &handlers.Native{}}
	_ = speech
	for {
	newRand:
		if HearedCount == len1 {
			break
		}
		rand := grand.Intn(len1)
		if w := markedkDaysWords[randMap[rand]]; w.Heared {
			goto newRand
		} else {
			w.Heared = true
			HearedCount++
			for _, w1 := range w.EngStardicts {
			speak: //判断频率，先念单词再念短语然后输入一次作为听写结果
				if w1.Frq <= frq {
					// golang_tts.SpeakText(w1.Word + "。")
					// speech.Speak(w1.Word + "。")
					// if w1.PrimaryAssociation != "" {
					// 	speech.Speak(w1.PrimaryAssociation)
					// }
					logic.FindAudioAndSpeak("./audio/edge-tts/", w1.Word)
					input := ""
					var nerverDictate interface{}
					_ = nerverDictate
					fmt.Scanln(&input)
					switch input {
					case "r": //repeat
						goto speak
					case "": //skip
						continue
					case "n": //nerver dictate
						nerverDictate = 1
					case "e": //end
						goto end
					default:
						if input != w1.Word {
							errResult += (w1.Word + "：" + input + "\n")
							w1.ErrDictation++
							w1.ErrRecordDictation += (input + "。")
							rightInput++
						} else {
							rightResult += (w1.Word + "：" + input + "\n")
							errInput++
						}
						w1.AllDictation += 1
					}
					// dao.EngStardict.Ctx(ctx).Where(do.EngStardict{Id: w1.Id}).Update(do.EngStardict{AllDictation: w1.AllDictation, ErrDictation: w1.ErrDictation, ErrRecordDictation: w1.ErrRecordDictation, NeedntDictation: nerverDictate})
				}
			}
			goto newRand
		}
	}
end:
	zqlFloat := float64(errInput) / float64(rightInput+errInput)
	fmt.Printf("\n正确率:%.2f，正确汇总：%s\n错误汇总：%s", zqlFloat, rightResult, errResult)
	dao.EngDictation.Ctx(ctx).Insert(do.EngDictation{
		StartTime: gtime.Now().String(),
		Right:     rightResult,
		Err:       errResult,
		Zql:       zqlFloat,
	})

}
