module local/app

go 1.22.2

replace local/equipment => ../equipment

replace local/snowboard => ../snowboard

replace local/prosnowboard => ../prosnowboard

require (
	local/equipment v0.0.0-00010101000000-000000000000
	local/prosnowboard v0.0.0-00010101000000-000000000000
	local/snowboard v0.0.0-00010101000000-000000000000
)
