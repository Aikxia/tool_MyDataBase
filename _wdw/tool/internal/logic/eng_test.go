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

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
)

var (
	days_to_add []int = []int{1, 2, 3, 5, 8, 13, 21}
)

func Test_将欧路词典意群存入数据库(t *testing.T) {
	str := `
	disclose 侧重指揭露或泄露鲜为人知或保密的事。
	expose 多指揭露丑闻、坏人坏事或各种阴谋。也可指某物暴露在外。
	uncover 主要指移去遮盖物，让东西显露出来。也可指揭露阴谋、秘密等。
	reveal 多指揭露一直隐藏或隐秘的东西，或启示超乎常人领导能力的真理。
	
	`
	arr := strings.Split(str, "\n\t")

	m := [][]string{}
	// m := make([][]string, 0)
	count := 0
	for i := 0; i < len(arr); i++ {
		if arr[i] == "" {
			m1 := []string{}
			for j := i + 1; j < len(arr); j++ {
				if arr[j] != "" {
					m1 = append(m1, arr[j])
				} else {
					m = append(m, m1)
					i = j - 1
					count++
					break
				}

			}
		}
	}

	groups := `揭露
	`

	mp := make(map[string][]string)
	arrG := strings.Split(groups, "\n\t")
	for i := 0; i < len(m); i++ {
		mp[arrG[i]] = m[i]
	}

	for k, v := range mp {
		if k == "" {
			continue
		}
		for _, v1 := range v {
			arr := strings.Split(v1, " ")
			value := ""
			if len(arr) == 2 {
				value = arr[1]
			}
			s := &entity.EngStardict{}
			dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().Sw, arr[0]).Scan(&s)
			if s == nil {
				println("找不到单词", arr[0])
			}
			if s.SenseGroupEudic != "" {
				s.SenseGroupEudic = s.SenseGroupEudic + "@" + k
			}
			if s.SenseGroupDescEudic != "" {
				s.SenseGroupDescEudic = s.SenseGroupDescEudic + "@\n" + value
			}
			_, err := dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().Sw, arr[0]).Update(s)
			fmt.Printf("err: %v\n", err)
		}
	}

}

func Test_生成意群json文件(t *testing.T) {

	// 创建一个嵌套的 map 数据结构
	data := make(map[string]map[string][]string)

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
	if true {
		dateStr = "2024-05-29"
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
			Words: `deem,imply,implication,deliberate,representative,persist,persistence,analysis,diagnosis,deduce,analogy,analogous,contrast,overlap,
			contradiction,contradict,diverse,nuance,induct,inductive,thorough,exemplify,demonstrate,determinant,determine,resolve,enquire,questionnaire`,
		})
}

func Test_生成今日单词heidisql数据查询语句(t *testing.T) {

	date_str := time.Now().Format("2006-01-02")
	var results []*entity.EngScheduleDays
	dao.EngScheduleDays.Ctx(context.Background()).WhereGTE(dao.EngScheduleDays.Columns().Day21, date_str).Scan(&results)
	words := []string{}
	for _, v := range results {
		if v.Day1 == date_str || v.Day2 == date_str || v.Day3 == date_str || v.Day5 == date_str || v.Day8 == date_str || v.Day13 == date_str || v.Day21 == date_str {
			res, _ := dao.EngScheduleDays.Ctx(context.Background()).Where(do.EngScheduleDays{LinkDate: v.LinkDate}).Fields(
				dao.EngScheduleDays.Columns().Words,
			).All()
			words = append(words, res.Array(dao.EngScheduleDays.Columns().Words)[0].String())
		}
	}
	println(fmt.Sprintf("SET @my_list = '%s';", strings.Join(words, ",")))
}
