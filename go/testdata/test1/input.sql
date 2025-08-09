-- @go_package main
-- @version 0.1

-- @name GetUser
-- @param id int
-- @field id int, name string
select id, name
from users
where id = ?
limit 1
;

-- @name GetSalons
select
    id,  -- @type int
    name,  -- @type sql.NullString
    address_id as address  -- @type sql.NullInt64
from salons
limit 10
;

--@name SearchSalonsWithQuery
--@param query string, query string, limit int
WITH salon_with_service AS (
    SELECT salon_id, id, name
    FROM services
)
SELECT
    s.id,  -- @type int
    s.name,  -- @type sql.NullString
    e.id as service_id  -- @type int
FROM salons s
JOIN salon_with_service e ON s.id = e.salon_id
WHERE s.name LIKE '%' || ? || '%'
    OR e.name LIKE '%' || ? || '%'
LIMIT ?
