SET @my_list = 'implication';

UPDATE stardict

SET
    tag = CASE
        WHEN tag NOT LIKE '%真经%' THEN CONCAT(tag, ' 真经')
        ELSE tag
        -- 替换多余的标签
        -- tag = REPLACE(tag, '807', '真经')
    END,
    first_meeting_date = CASE
        WHEN (
            first_meeting_date IS NULL
            OR first_meeting_date = ''
        ) THEN '2023-06-02'
        ELSE first_meeting_date
    END
WHERE
    FIND_IN_SET(sw, @my_list) > 0;