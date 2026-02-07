package entity

type Brand int16

const (
	BrandLaba Brand = iota + 1
	BrandSkvot
	BrandRobot
)

type Provider int16

const (
	ProviderHubspot Provider = iota + 1
	ProviderFacebookPixel
	ProviderFacebookApp
	ProviderKlaviyo
	ProviderMonobankU2Payment
)

type ObjectType int16

type DataType int16

const (
	DataTypeString DataType = iota + 1
	DataTypeNumber
	DataTypeBoolean
	DataTypeEmail
	DataTypeTimezone
)
