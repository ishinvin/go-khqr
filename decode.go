package khqr

import (
	"strconv"
	"strings"
)

// fieldMaps holds pre-built tag -> field pointer maps used during decoding.
type fieldMaps struct {
	topLevel   map[string]*string
	individual map[string]*string
	merchant   map[string]*string
	additional map[string]*string
	language   map[string]*string
}

// decodeMaps builds all field maps once for the decode pass.
func decodeMaps(data *rawDecodedData) fieldMaps {
	return fieldMaps{
		topLevel: map[string]*string{
			tagPayloadFormatIndicator: &data.PayloadFormatIndicator,
			tagPointOfInitiation:      &data.PointOfInitiationMethod,
			tagUnionPay:               &data.UPIAccountInfo,
			tagMerchantCategoryCode:   &data.MerchantCategoryCode,
			tagCurrency:               &data.TransactionCurrency,
			tagAmount:                 &data.TransactionAmount,
			tagCountryCode:            &data.CountryCode,
			tagMerchantName:           &data.MerchantName,
			tagMerchantCity:           &data.MerchantCity,
			tagCRC:                    &data.CRC,
		},
		individual: map[string]*string{
			subtagGlobalID:      &data.BakongAccountID,
			subtagAccountInfo:   &data.AccountInfo,
			subtagAcquiringBank: &data.AcquiringBank,
		},
		merchant: map[string]*string{
			subtagGlobalID:      &data.BakongAccountID,
			subtagMerchantID:    &data.MerchantID,
			subtagAcquiringBank: &data.AcquiringBank,
		},
		additional: map[string]*string{
			subtagBillNumber:    &data.BillNumber,
			subtagMobileNumber:  &data.MobileNumber,
			subtagStoreLabel:    &data.StoreLabel,
			subtagTerminalLabel: &data.TerminalLabel,
			subtagPurpose:       &data.Purpose,
		},
		language: map[string]*string{
			subtagLanguagePreference: &data.AltLanguagePreference,
			subtagMerchantNameAlt:    &data.AltMerchantName,
			subtagMerchantCityAlt:    &data.AltMerchantCity,
		},
	}
}

// decode parses a KHQR string without validating CRC, returning the decoded data.
func decode(qr string) (*DecodedData, error) {
	raw, err := decodeRaw(qr)
	if err != nil {
		return nil, err
	}
	return raw.toDecodedData(), nil
}

// decodeRaw parses a KHQR string without validating CRC, keeping OneLink and MaxPayments as written.
func decodeRaw(qr string) (*rawDecodedData, error) {
	entries, err := parseTLV(strings.TrimSpace(qr))
	if err != nil {
		return nil, ErrInvalidQR
	}

	data := &rawDecodedData{}
	dm := decodeMaps(data)
	for _, entry := range entries {
		if err := decodeEntry(entry, data, dm); err != nil {
			return nil, err
		}
	}
	return data, nil
}

// toDecodedData returns DecodedData with tag 99 sub-tags 02 to 04 parsed; invalid values are dropped.
func (data *rawDecodedData) toDecodedData() *DecodedData {
	decoded := data.DecodedData
	if decoded.UniqueID != nil && !uniqueIDRegex.MatchString(*decoded.UniqueID) {
		decoded.UniqueID = nil
	}
	decoded.OneLink, decoded.MaxPayments = parseOneLinkFields(data.OneLink, data.MaxPayments)
	return &decoded
}

// decodeEntry dispatches a single top-level TLV entry to the appropriate handler.
func decodeEntry(entry tlv, data *rawDecodedData, dm fieldMaps) error {
	if ptr := dm.topLevel[entry.Tag]; ptr != nil {
		*ptr = entry.Value
		return nil
	}

	switch entry.Tag {
	case tagIndividualAccount:
		data.MerchantType = Individual
		return decodeSubtags(entry.Value, dm.individual)
	case tagMerchantAccount:
		data.MerchantType = Merchant
		return decodeSubtags(entry.Value, dm.merchant)
	case tagAdditionalData:
		return decodeSubtags(entry.Value, dm.additional)
	case tagLanguageTemplate:
		return decodeSubtags(entry.Value, dm.language)
	case tagTimestamp:
		return data.decodeTag99(entry.Value)
	}
	return nil
}

// decodeSubtags parses nested TLV data and assigns values to the mapped fields.
func decodeSubtags(value string, fields map[string]*string) error {
	entries, err := parseTLV(value)
	if err != nil {
		return ErrInvalidQR
	}
	for _, e := range entries {
		if ptr := fields[e.Tag]; ptr != nil {
			*ptr = e.Value
		}
	}
	return nil
}

// decodeTag99 decodes tag 99, keeping sub-tags 02 to 04 as pointers so an empty one is not lost.
func (data *rawDecodedData) decodeTag99(value string) error {
	entries, err := parseTLV(value)
	if err != nil {
		return ErrInvalidQR
	}
	for _, e := range entries {
		switch e.Tag {
		case subtagCreationTimestamp:
			data.CreationTimestamp = e.Value
		case subtagExpirationTimestamp:
			data.ExpirationTimestamp = e.Value
		case subtagUniqueID:
			data.UniqueID = &e.Value
		case subtagOneLink:
			data.OneLink = &e.Value
		case subtagMaxPayments:
			data.MaxPayments = &e.Value
		}
	}
	return nil
}

// parseOneLinkFields parses tag 99's OneLink flag and max payments; invalid values yield nil.
func parseOneLinkFields(oneLink, maxPayments *string) (*bool, *int) {
	var flag *bool
	if oneLink != nil && (*oneLink == oneLinkYes || *oneLink == oneLinkNo) {
		v := *oneLink == oneLinkYes
		flag = &v
	}

	var limit *int
	if maxPayments != nil && maxPaymentsRegex.MatchString(*maxPayments) {
		if n, err := strconv.Atoi(*maxPayments); err == nil {
			limit = &n
		}
	}
	return flag, limit
}
