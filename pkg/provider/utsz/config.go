package utsz

type Config struct {
	Rules []Rule `mapstructure:"rules,omitempty"`
}

type Rule struct {
	Peer           *string  `mapstructure:"peer,omitempty"`
	Item           *string  `mapstructure:"item,omitempty"`
	TurnoverType   *string  `mapstructure:"turnoverType,omitempty"`
	ConsumeType    *string  `mapstructure:"consumeType,omitempty"`
	Method         *string  `mapstructure:"method,omitempty"`
	Separator      *string  `mapstructure:"sep,omitempty"`
	Time           *string  `mapstructure:"time,omitempty"`
	TimestampRange *string  `mapstructure:"timestamp_range,omitempty"`
	MethodAccount  *string  `mapstructure:"methodAccount,omitempty"`
	TargetAccount  *string  `mapstructure:"targetAccount,omitempty"`
	FullMatch      bool     `mapstructure:"fullMatch,omitempty"`
	Tags           *string  `mapstructure:"tags,omitempty"`
	Ignore         bool     `mapstructure:"ignore,omitempty"`
	MinPrice       *float64 `mapstructure:"minPrice,omitempty"`
	MaxPrice       *float64 `mapstructure:"maxPrice,omitempty"`
	DineSeq        *int     `mapstructure:"dineSeq,omitempty"`
	LocationName   *string  `mapstructure:"locationName,omitempty"`
	PosCode        *string  `mapstructure:"posCode,omitempty"`
}
