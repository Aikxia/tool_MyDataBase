package main

import (
	"context"
	"fmt"
	"math"
	"strings"

	"tool/internal/dao"
	"tool/internal/model/do"
	"tool/internal/model/entity"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/os/gtime"

	"tool/internal/logic"

	"github.com/hbollon/go-edlib"
	// "github.com/kljensen/snowball"
	// stemmed, _ := snowball.Stem(v, "english", true) // played->play elaborate->elabor 提取词干的，elaborate不适用
	"regexp"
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
/*
	htgotts "github.com/hegedustibor/htgo-tts"
	handlers "github.com/hegedustibor/htgo-tts/handlers"
	voices "github.com/hegedustibor/htgo-tts/voices"

	speech := htgotts.Speech{Folder: "audio", Language: voices.EnglishUK, Handler: &handlers.Native{}}
	_ = speech
	if w1.PrimaryAssociation != "" {
		speech.Speak(w1.PrimaryAssociation)
	}
*/
/*
	golang_tts "github.com/zhaopuyang/golang-tts"
	golang_tts.SpeakText(w1.Word + "。")
*/
type Dictation struct {
	EngStardicts map[string]entity.EngStardict //这样可以内部随机
	Heared       bool
}

func main_背单词时听写前三天的单词() {
	ctx := context.Background()
	frq := 99999999                                           // frq := 8000                                               //大于改频率的不听写
	before3days := gtime.Now().AddDate(0, 0, -4).StartOfDay() //目前听写前三天的

	randMap, i := make(map[int]*Dictation), 0
	errResult, rightResult, errInput, rightInput := "", "", 0, 0
	SWordsSql := make(map[string]string)           //sql:意群
	AWordDictation := make(map[string]interface{}) //句子
	AWordSql := make(map[string]string)            //sql:句子
	all := []entity.EngScheduleDays{}
	dao.EngScheduleDays.Ctx(ctx).WhereGT(dao.EngScheduleDays.Columns().LinkDate, before3days).Scan(&all)
	for _, v := range all {
		for _, v1 := range strings.Split(v.AWordDictation, ",") {
			AWordDictation[v1] = nil
		}
		AWordSql[v.ASourceAndWords] = v.AWordAndSentences
		arr := strings.Split(v.SWordDictation, "\n")
		for _, v1 := range arr {
			d := &Dictation{EngStardicts: make(map[string]entity.EngStardict)}
			randMap[i] = d
			i++
			for _, v2 := range strings.Split(v1, ",") {
				EngStardict := entity.EngStardict{}
				dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v2).Scan(&EngStardict)
				d.EngStardicts[v2] = EngStardict
			}
		}
		SWordsSql[v.SWordsSql] = v.SAssociation
	}

	//读一遍句子
	if false {
		for w1, _ := range AWordDictation {
			if w1 == "" {
				continue
			}
		speakSentence:
			logic.FindAudioAndSpeak("./audio/articles/", w1)
			input := ""
			fmt.Scanln(&input)
			switch input {
			case "r": //repeat
				goto speakSentence
			case "": //skip
				continue
			case "e": //end
				goto endSpeakSentence
			}
		}
	endSpeakSentence:
	}

	//听写意群词汇
	for _, w := range randMap {
		w.Heared = true
		for _, w1 := range w.EngStardicts {
		speak: //判断频率，先念单词再念短语然后输入一次作为听写结果
			if w1.Frq <= frq && w1.NeedntDictation != 1 {
				if w1.Word == "" {
					continue
				}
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
				dao.EngStardict.Ctx(ctx).Where(do.EngStardict{Id: w1.Id}).Update(do.EngStardict{AllDictation: w1.AllDictation, ErrDictation: w1.ErrDictation, ErrRecordDictation: w1.ErrRecordDictation, NeedntDictation: nerverDictate})
			}
		}
	}

end:
	zqlFloat := float64(errInput) / float64(rightInput+errInput)
	zqlFloatRounded := math.Round(zqlFloat*100) / 100
	if float64(rightInput+errInput) == 0 {
		zqlFloatRounded = -1
	}
	fmt.Printf("\n正确率:%.2f，正确汇总：%s\n错误汇总：%s\n", zqlFloat, rightResult, errResult)
	dao.EngDictation.Ctx(ctx).Insert(do.EngDictation{
		StartTime: gtime.Now().String(),
		Right:     rightResult,
		Err:       errResult,
		Zql:       zqlFloatRounded,
	})

	fmt.Printf("\n\n读了的句子: %v\n", AWordSql)
	fmt.Printf("\n\n听写的意群词汇: %v\n", SWordsSql)
}

func main() {
	ctx := context.Background()
	frq := 99999999 // frq := 8000
	randMap := make(map[int]*Dictation)
	// randMap := make([]*Dictation, 0)
	errResult, rightResult, errInput, rightInput := "", "", 0, 0
	all := ""
	EngStardict, otherWordsStarDict := []entity.EngStardict{}, []entity.EngStardict{}
	dao.EngStardict.Ctx(ctx).Wheref("needntDictation=6 or needntDictation=5 or needntDictation=2").
		Wheref("frq> 5600  AND frq <5615").Scan(&EngStardict)
	for i, v := range EngStardict {
		d := &Dictation{EngStardicts: make(map[string]entity.EngStardict)}
		d.EngStardicts[v.Word] = v
		randMap[i] = d
		_ = i
		// randMap = append(randMap, d)
	}
	len := len(randMap)

	// 其他独立的需要听写的单词
	otherWords := `embrace,discriminate,freight,connotation,perception,socioeconomic,bias,resume,affiliate,merit,,discern,`
	otherWordsSql := ""
	for _, v := range strings.Split(otherWords, ",") {
		if v != "" {
			otherWordsSql += ("'" + v + "',")
		}
	}
	otherWordsSql = strings.TrimRight(otherWordsSql, ",")
	dao.EngStardict.Ctx(ctx).Wheref("word in(%s)", otherWordsSql).
		Scan(&otherWordsStarDict)
	for i, v := range otherWordsStarDict {
		d := &Dictation{EngStardicts: make(map[string]entity.EngStardict)}
		d.EngStardicts[v.Word] = v
		randMap[i+len+1] = d
	}

	//听写意群词汇
	for _, w := range randMap {
		w.Heared = true
		for _, w1 := range w.EngStardicts {
		speak: //判断频率，先念单词再念短语然后输入一次作为听写结果
			if w1.Frq <= frq && w1.NeedntDictation != 1 {
				if w1.Word == "" {
					continue
				}
				all += (w1.Word + ",")
				logic.FindAudioAndSpeak("./audio/words/", w1.Word)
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
				case "h": //hint primary association,sentence,association
					printHint(w1.Word, w1.PrimaryAssociation, "primary association")
					s := []entity.EngStardict{}
					dao.EngStardict.Ctx(ctx).WhereLike(dao.EngStardict.Columns().Association, "% "+w1.Word+"%").Scan(&s)
					for _, v1 := range s {
						printHint(w1.Word, v1.Association, "sentence")
					}
					s = []entity.EngStardict{}
					dao.EngStardict.Ctx(ctx).WhereLike(dao.EngStardict.Columns().Sentences, "% "+w1.Word+"%").Scan(&s)
					for _, v1 := range s {
						printHint(w1.Word, v1.Sentences, "association")
					}
					goto speak
				default:
					if input != w1.Word {
						errResult += (w1.Word + "：" + input + "\n")
						w1.ErrDictation++
						w1.ErrRecordDictation += (input + "。")
						errInput++
						println("=err=")
					} else {
						rightResult += (w1.Word + "：" + input + "\n")
						rightInput++
						println("=right=")
					}
					w1.AllDictation += 1
				}
				dao.EngStardict.Ctx(ctx).Where(do.EngStardict{Id: w1.Id}).Update(do.EngStardict{AllDictation: w1.AllDictation, ErrDictation: w1.ErrDictation, ErrRecordDictation: w1.ErrRecordDictation, NeedntDictation: nerverDictate})
			}
		}
	}

end:
	zqlFloat := float64(rightInput) / float64(rightInput+errInput)
	zqlFloatRounded := math.Round(zqlFloat*100) / 100
	if float64(rightInput+errInput) == 0 {
		zqlFloatRounded = -1
	}
	_ = zqlFloatRounded
	fmt.Printf("\n正确率:%.2f，正确汇总：%s\n错误汇总：%s\n", zqlFloat, rightResult, errResult)
	dao.EngDictation.Ctx(ctx).Insert(do.EngDictation{StartTime: gtime.Now().String(), Right: rightResult, Err: errResult, Zql: zqlFloatRounded})
	fmt.Printf("all dictated words: %v\n", all)
}

func printHint(word, in, title string) {
	re := regexp.MustCompile(`[\p{Han}]`) // 匹配所有汉字
	in = re.ReplaceAllString(in, "_")
	arr := strings.Split(in, " ")
	similarityMax, index := float32(0.0), 0
	for i, v := range arr {
		similarity := edlib.JaroWinklerSimilarity(v, word)
		if similarity > similarityMax {
			similarityMax = similarity
			index = i
		}
	}
	arr[index] = "__"
	println("="+title+"=\n", strings.Join(arr, " "))
}
