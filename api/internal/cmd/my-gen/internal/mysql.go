package internal

import (
	"api/internal/utils"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

type mysql struct {
	common
}

func (dbHandler mysql) GetFieldList(ctx context.Context, group, table string) (fieldList []MyGenField) {
	/* fieldListTmp, _ := g.DB(group).GetAll(ctx, `SHOW FULL COLUMNS FROM `+"`"+table+"`")
	fieldList = make([]MyGenField, len(fieldListTmp))
	for k, v := range fieldListTmp {
		field := MyGenField{
			FieldRaw:     v[`Field`].String(),
			FieldTypeRaw: v[`Type`].String(),
			IsNull:       v[`Null`].Bool(),
			Default:      v[`Default`].Interface(),
			Comment:      v[`Comment`].String(),
		}
		if v[`Extra`].String() == `auto_increment` {
			field.IsAutoInc = true
		}
		fieldList[k] = field
	} */
	fieldListTmp, _ := g.DB(group).TableFields(ctx, table)
	fieldList = make([]MyGenField, len(fieldListTmp))
	for _, v := range fieldListTmp {
		field := MyGenField{
			FieldRaw:     v.Name,
			FieldTypeRaw: v.Type,
			IsNull:       v.Null,
			Default:      v.Default,
			Comment:      v.Comment,
		}
		if v.Extra == `auto_increment` {
			field.IsAutoInc = true
		}
		fieldList[v.Index] = field
	}
	return
}

func (dbHandler mysql) GetKeyList(ctx context.Context, group, table string) (keyList []MyGenKey) {
	keyListTmp, _ := g.DB(group).GetAll(ctx, `SHOW KEYS FROM `+"`"+table+"`")
	fieldList := dbHandler.GetFieldList(ctx, group, table)
	keyNameList := []string{}
	fieldArrMap := map[string][]string{}
	for _, v := range keyListTmp {
		keyName := v[`Key_name`].String()
		if !slices.Contains(keyNameList, keyName) {
			keyNameList = append(keyNameList, keyName)
		}
		fieldArrMap[keyName] = append(fieldArrMap[keyName], v[`Column_name`].String())
	}
	for _, keyName := range keyNameList {
		key := MyGenKey{}
		for _, v := range fieldArrMap[keyName] {
			for _, field := range fieldList {
				if v == field.FieldRaw {
					key.FieldList = append(key.FieldList, field)
					break
				}
			}
		}
		if keyName == `PRIMARY` {
			key.IsPrimary = true
		}
		for _, v := range keyListTmp {
			if keyName == v[`Key_name`].String() {
				key.IsUnique = !v[`Non_unique`].Bool()
				break
			}
		}
		keyList = append(keyList, key)
	}
	return
}

func (dbHandler mysql) GetFieldType(ctx context.Context, field MyGenField, group, table string) (fieldType MyGenFieldType) {
	if strings.Contains(field.FieldTypeRaw, `int`) && !strings.Contains(field.FieldTypeRaw, `point`) { //int等类型
		fieldType = TypeInt
		if strings.Contains(field.FieldTypeRaw, `unsigned`) {
			fieldType = TypeIntU
		}
	} else if strings.Contains(field.FieldTypeRaw, `decimal`) || strings.Contains(field.FieldTypeRaw, `float`) || strings.Contains(field.FieldTypeRaw, `double`) { //float类型
		fieldType = TypeFloat
		if strings.Contains(field.FieldTypeRaw, `unsigned`) {
			fieldType = TypeFloatU
		}
	} else if strings.Contains(field.FieldTypeRaw, `varchar`) { //varchar类型
		fieldType = TypeVarchar
	} else if strings.Contains(field.FieldTypeRaw, `char`) { //char类型
		fieldType = TypeChar
	} else if strings.Contains(field.FieldTypeRaw, `text`) { //text类型
		fieldType = TypeText
	} else if strings.Contains(field.FieldTypeRaw, `json`) { //json类型
		fieldType = TypeJson
	} else if strings.Contains(field.FieldTypeRaw, `datetime`) { //datetime类型
		fieldType = TypeDatetime
	} else if strings.Contains(field.FieldTypeRaw, `date`) { //date类型
		fieldType = TypeDate
	} else if strings.Contains(field.FieldTypeRaw, `timestamp`) { //timestamp类型
		fieldType = TypeTimestamp
	} else if strings.Contains(field.FieldTypeRaw, `time`) { //time类型
		fieldType = TypeTime
	}
	return
}

func (dbHandler mysql) GetFieldLimitStr(ctx context.Context, field MyGenField, group, table string) (fieldLimitStr string) {
	if fieldLimitStrTmp := utils.NewRegexp(`.*\((\d*)\)`).FindStringSubmatch(field.FieldTypeRaw); len(fieldLimitStrTmp) > 1 {
		fieldLimitStr = fieldLimitStrTmp[1]
	}
	return
}

func (dbHandler mysql) GetFieldLimitInt(ctx context.Context, field MyGenField, group, table string) (fieldLimitInt MyGenFieldLimitInt) {
	switch {
	case strings.Contains(field.FieldTypeRaw, `tinyint`):
		fieldLimitInt.Size = 1
		fieldLimitInt.Min = `-128`
		fieldLimitInt.Max = `127`
		fieldLimitInt.Type = `int8`
		if strings.Contains(field.FieldTypeRaw, `unsigned`) {
			fieldLimitInt.Min = `0`
			fieldLimitInt.Max = `255`
		}
	case strings.Contains(field.FieldTypeRaw, `smallint`):
		fieldLimitInt.Size = 2
		fieldLimitInt.Min = `-32768`
		fieldLimitInt.Max = `32767`
		fieldLimitInt.Type = `int16`
		if strings.Contains(field.FieldTypeRaw, `unsigned`) {
			fieldLimitInt.Min = `0`
			fieldLimitInt.Max = `65535`
		}
	case strings.Contains(field.FieldTypeRaw, `mediumint`):
		fieldLimitInt.Size = 3
		fieldLimitInt.Min = `-8388608`
		fieldLimitInt.Max = `8388607`
		fieldLimitInt.Type = `int` //`int32`
		if strings.Contains(field.FieldTypeRaw, `unsigned`) {
			fieldLimitInt.Min = `0`
			fieldLimitInt.Max = `16777215`
		}
	case strings.Contains(field.FieldTypeRaw, `bigint`):
		fieldLimitInt.Size = 8
		fieldLimitInt.Min = `-9223372036854775808`
		fieldLimitInt.Max = `9223372036854775807`
		fieldLimitInt.Type = `int` //`int64`
		if strings.Contains(field.FieldTypeRaw, `unsigned`) {
			fieldLimitInt.Min = `0`
			fieldLimitInt.Max = `18446744073709551615`
		}
	case strings.Contains(field.FieldTypeRaw, `int`):
		fieldLimitInt.Size = 4
		fieldLimitInt.Min = `-2147483648`
		fieldLimitInt.Max = `2147483647`
		fieldLimitInt.Type = `int` //`int32`
		if strings.Contains(field.FieldTypeRaw, `unsigned`) {
			fieldLimitInt.Min = `0`
			fieldLimitInt.Max = `4294967295`
		}
	}
	if field.IsAutoInc || strings.Contains(field.FieldTypeRaw, `unsigned`) {
		fieldLimitInt.Type = fmt.Sprintf(`u%s`, fieldLimitInt.Type)
	}
	if field.IsAutoInc {
		fieldLimitInt.Min = `1`
	}
	return
}

func (dbHandler mysql) GetFieldLimitFloat(ctx context.Context, field MyGenField, group, table string) (fieldLimitFloat MyGenFieldLimitFloat) {
	fieldLimitFloatTmp := utils.NewRegexp(`.*\((\d*),(\d*)\)`).FindStringSubmatch(field.FieldTypeRaw)
	if len(fieldLimitFloatTmp) < 3 {
		fieldLimitFloatTmp = []string{``, `10`, `2`}
	}
	fieldLimitFloat.Size = gconv.Int(fieldLimitFloatTmp[1])
	fieldLimitFloat.Precision = gconv.Int(fieldLimitFloatTmp[2])
	if strings.Contains(field.FieldTypeRaw, `decimal`) /* || strings.Contains(field.FieldTypeRaw, `float`) || strings.Contains(field.FieldTypeRaw, `double`) */ {
		maxInt := `0`
		if fieldLimitFloat.Size-fieldLimitFloat.Precision > 0 {
			maxInt = strings.Repeat(`9`, fieldLimitFloat.Size-fieldLimitFloat.Precision)
		}
		fieldLimitFloat.Max = maxInt + `.` + strings.Repeat(`9`, fieldLimitFloat.Precision)
		fieldLimitFloat.Min = `-` + fieldLimitFloat.Max
	}
	if strings.Contains(field.FieldTypeRaw, `unsigned`) {
		fieldLimitFloat.Min = `0`
	}
	return
}

func (dbHandler mysql) GetFuncFieldFormat(dbFuncCode MyGenDbFuncCode, field string) (fieldFormat string) {
	// 默认以Mysql为主，所以Mysql直接返回field
	fieldFormat = field //默认值
	return
}
