module local/prosnowboard

go 1.22.2

replace local/snowboard => ../snowboard

replace local/equipment => ../equipment

require local/snowboard v0.0.0-00010101000000-000000000000

require local/equipment v0.0.0-00010101000000-000000000000 // indirect
