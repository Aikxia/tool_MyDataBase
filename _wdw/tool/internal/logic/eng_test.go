package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"tool/internal/dao"
	"tool/internal/model/do"
	"tool/internal/model/entity"

	"github.com/gogf/gf/container/gset"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
)

var (
	days_to_add []int = []int{1, 2, 3, 5, 8, 13, 21}
)

func Test_将欧路词典意群存入数据库(t *testing.T) {
	str := `
announce 多指首次宣布大家感兴趣或可满足大家好奇心的事情。
declare 侧重正式就某事清楚明白地宣布。
proclaim 指官方宣布重大事件或施政方针，语体比announce正式。
pronounce 词义与announce,declare接近，但较多用于指法律判决方面的宣布。
advertise 指通过文字和图像资料等的反复宣传而引起公众的注意，有时隐含令人不快或言过其实的意味。
broadcast 专指利用广播或电视传播消息或发表见解。
publish 专指通过报刊或其它媒介向公众公布事情。
`
	isCheckFreq := false

	arr := strings.Split(str, "\n")
	for i := 0; i < len(arr); i++ {
		if arr[i] == "" {
			arr = append(arr[:i], arr[i+1:]...)
			i--
		}
	}

	groups := `语言,交流,宣布`
	arrG := strings.Split(groups, ",")

	for _, v := range arr {
		v1 := strings.Split(v, " ")
		s := &entity.EngStardict{}
		dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().Word, v).Scan(&s)
		if s == nil {
			println("找不到单词", v)
			continue
		}
		// if s.SenseGroupEudic != "" && s.SenseGroupEudic != arrG[2] {
		// 	s.SenseGroupEudic = s.SenseGroupEudic + "#" + arrG[2]
		// } else {
		// 	s.SenseGroupEudic = arrG[2]
		// }
		// if s.SenseGroupDescEudic != "" && s.SenseGroupDescEudic != v1[1] {
		// 	s.SenseGroupDescEudic = s.SenseGroupDescEudic + "#\n" + v1[1]
		// } else {
		// 	s.SenseGroupDescEudic = v1[1]
		// }
		if isCheckFreq && s.Frq > 12000 {
			continue
		}
		if s.SenseGroup == "" {
			s.SenseGroup = arrG[0]
		}
		if s.SenseGroup1 == "" {
			s.SenseGroup1 = arrG[1]
		}
		if s.SenseGroup2 != "" && s.SenseGroup2 != arrG[2] {
			s.SenseGroup2 = s.SenseGroup2 + "#\n" + arrG[2]
		} else {
			s.SenseGroup2 = arrG[2]
		}
		if s.SenseGroup2Desc != "" && s.SenseGroup2Desc != v1[1] {
			s.SenseGroup2Desc = s.SenseGroup2Desc + "#\n" + v1[1]
		} else {
			s.SenseGroup2Desc = v1[1]
		}
		_, err := dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().Word, v1[0]).Update(do.EngStardict{
			SenseGroup:      s.SenseGroup,
			SenseGroup1:     s.SenseGroup1,
			SenseGroup2:     s.SenseGroup2,
			SenseGroup2Desc: s.SenseGroup2Desc,
		})
		if err != nil {
			fmt.Printf("err: %v\n", err)
		}

	}

}

func Test_生成意群json文件(t *testing.T) {

	// 创建一个嵌套的 map 数据结构
	data := make(map[string]map[string][]string)

	//3个意群都不为空的
	var results []*entity.EngStardict
	dao.EngStardict.Ctx(context.Background()).WhereNotNull(dao.EngStardict.Columns().SenseGroup).Fields("DISTINCT sense_group").Scan(&results)
	for _, v := range results {
		data[v.SenseGroup] = make(map[string][]string)
		var results1 []*entity.EngStardict
		dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().SenseGroup, v.SenseGroup).Fields("DISTINCT sense_group_1,sense_group_2,sense_group").Scan(&results1)
		for _, v1 := range results1 {
			var results2 []*entity.EngStardict
			dao.EngStardict.Ctx(context.Background()).Where(do.EngStardict{SenseGroup: v1.SenseGroup, SenseGroup1: v1.SenseGroup1}).WhereNotNull(dao.EngStardict.Columns().SenseGroup2).
				Fields("DISTINCT sense_group_2").Scan(&results2)
			res := []string{}
			for _, v2 := range results2 {
				res = append(res, v2.SenseGroup2)
			}
			data[v.SenseGroup][v1.SenseGroup1] = res
		}
	}

	//

	var err error
	jsonData, err := json.MarshalIndent(data, "", "  ")
	file, err := os.Create("意群.json")
	defer file.Close()
	_, err = file.Write(jsonData)
	_ = err
}

func Test_插入从今天起的记忆曲线日历(t *testing.T) {
	dateStr := ""
	today := time.Time{}
	if false {
		dateStr = "2024-06-08"
		today, _ = time.Parse("2006-01-02", dateStr)
	} else {
		today = time.Now()
		year, month, day := today.Date()
		dateStr = fmt.Sprintf("%d-%02d-%02d", year, int(month), day)
	}

	allDays := []string{dateStr}
	for _, days := range days_to_add {
		days -= 1
		newDate := today.AddDate(0, 0, days)
		newDateStr := newDate.Format("2006-01-02")
		allDays = append(allDays, newDateStr)
	}

	dao.EngScheduleDays.Ctx(context.Background()).Insert(
		do.EngScheduleDays{
			LinkDate: allDays[0],
			Day1:     allDays[1],
			Day2:     allDays[2],
			Day3:     allDays[3],
			Day5:     allDays[4],
			Day8:     allDays[5],
			Day13:    allDays[6],
			Day21:    allDays[7],
			Words: `franchise,franchiser,nominate,nominal,checklist,succession,successive,ethic,affirmative,affirm,proclaim,
clarification,implement,Latin,Jewish,Arabian,Portuguese,Swiss,soviet,euro,endow,endowment,slogan,
lease,leaseholder,commercialise,discounter,voucher,coupon,invoice,taxation,levy,tariff,dutiable,
,,vote,ambition,hint,declare,viewpoint,standpoint,outlook,suggest,state,,announce,clarify,assist,encourage,
monitor,admit,African,European,harmony,steadily,finance,fund,donate,advertise,purchase,afford,
,retailer,promotion,swap,receipt,tax,duty`,
		})
}

func Test_生成今日单词heidisql数据查询语句(t *testing.T) {
	date_str := ""
	date_str = time.Now().Format("2006-01-02")
	// date_str = "2024-08-01"
	var results []*entity.EngScheduleDays
	dao.EngScheduleDays.Ctx(context.Background()).WhereGTE(dao.EngScheduleDays.Columns().Day21, date_str).Scan(&results)
	words, eudic, group2 := []string{}, gset.New(), gset.New()
	for _, v := range results {
		if v.Day1 == date_str || v.Day2 == date_str || v.Day3 == date_str || v.Day5 == date_str || v.Day8 == date_str || v.Day13 == date_str || v.Day21 == date_str {
			d := entity.EngScheduleDays{}
			dao.EngScheduleDays.Ctx(context.Background()).Where(do.EngScheduleDays{LinkDate: v.LinkDate}).Fields(
				dao.EngScheduleDays.Columns().Words).Scan(&d)
			words = append(words, d.Words)

		}
	}
	wordsStr := strings.Join(words, ",")
	words = strings.Split(wordsStr, ",")
	//今日词汇
	println(fmt.Sprintf("SET @my_list = '%s';", wordsStr))
	s := []entity.EngStardict{}
	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().Sw, words).Scan(&s)
	for _, v := range s {
		if v.SenseGroupEudic != "" {
			eudic.Add(v.SenseGroupEudic)
		}
		if v.SenseGroup2 != "" {
			group2.Add(v.SenseGroup2)
		}
	}
	s, words = []entity.EngStardict{}, []string{}
	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().SenseGroupEudic, eudic.Slice()).Scan(&s)
	for _, v := range s {
		words = append(words, v.Sw)
	}
	//欧陆意群
	println(fmt.Sprintf("SET @my_list = '%s';", strings.Join(words, ",")))
	s, words = []entity.EngStardict{}, []string{}
	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().SenseGroup2, group2.Slice()).Scan(&s)
	for _, v := range s {
		words = append(words, v.Sw)
	}
	//SenseGroup2
	println(fmt.Sprintf("SET @my_list = '%s';", strings.Join(words, ",")))
}
