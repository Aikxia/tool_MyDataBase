-- 定义用户定义变量
SET @my_list = 'hood,albeit';

SELECT  
	`id`,
    `word`, 
    `phonetic`,
    `phoneticSimilar`,
    `exchange`,
    `primary_association`,
    `translation`,  
     `otherTrans`, 
    `frq`,
    `senseGroup`,  
    `senseGroup1`,  
    `senseGroup2`, 
    `senseGroup2Desc`, 
    `firstMeetingDate`,  
    `familiarityRead`,   
    `familiarityListen`,  
    `transCN`,  
    `phoneticSimilar`,
	`word`,   
    `spellSimilar`, 
    `synonymGroup`, 
    `synonymGroupDesc`,
    `antonym`, 
    `common_collection`, 
    `sentences`,  
    `root`, 
    `root_exchange`,
    `affix` ,
    `primary_in_sense_group`
FROM `sqlite3`.`stardict` 
WHERE FIND_IN_SET(word, @my_list) > 0 -- AND frq <=12000
ORDER BY FIND_IN_SET(word, @my_list)
LIMIT 1000;