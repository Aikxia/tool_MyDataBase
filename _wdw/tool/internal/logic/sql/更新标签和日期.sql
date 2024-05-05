SET @my_list = 'domestic,synthetic';

UPDATE stardict
SET
    tag = CONCAT(tag, ' 538'),
    -- 替换多余的标签
    -- tag = REPLACE(tag, '807', '真经')
    first_meeting_date = '2023-10-03'
WHERE
    FIND_IN_SET(sw, @my_list) > 0;