SET @my_list = '';

UPDATE stardict

SET
    tag = CASE
        WHEN tag NOT LIKE '%真经%' THEN CONCAT(tag, '')
        ELSE tag
        -- 替换多余的标签
        -- tag = REPLACE(tag, '807', '真经')
    END,
    firstMeetingDate = CASE
        WHEN (firstMeetingDate IS NULL OR firstMeetingDate='') THEN '2024-11-05'
        ELSE firstMeetingDate
    END
WHERE
    FIND_IN_SET(word, @my_list) > 0;
    
