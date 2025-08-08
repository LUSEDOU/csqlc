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
