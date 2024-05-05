-- 定义用户定义变量
SET @my_list = 'domestic,synthetic';

CREATE PROCEDURE example_procedure() 
BEGIN 
DECLARE
	is_true BOOLEAN;
	SET is_true = TRUE;
	IF is_true THEN
	SELECT
	    `id`,
	    `sw`,
	    `tag`,
	    `sense_group`,
	    `sense_group_1`,
	    `sense_group_2`,
	    `first_meeting_date`,
	    `familiarity_read`,
	    `familiarity_listen`,
	    `primary_association`,
	    `translation`,
	    `other_trans`,
	    `translation_myself_inChinese`,
	    `phonetic_similar`,
	    `word`,
	    `similar_word_spelling`,
	    `synonym_group`,
	    `synonym_group_desc`,
	    `antonym`,
	    `common_collection`,
	    `sentences`,
	    `root`,
	    `root_exchange`,
	    `affix`
	FROM `sqlite3`.`stardict`
	LIMIT 1;

END
	IF;
END