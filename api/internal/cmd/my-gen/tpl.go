package my_gen

import (
	"api/internal/cmd/my-gen/internal"
	"api/internal/utils"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/fatih/color"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
)

type myGenTpl struct {
	Option             *myGenOption
	DbHandler          internal.MyGenDbHandler  //数据库处理器
	FieldStyle         internal.MyGenFieldStyle //表字段命名风格
	Link               string                   //当前数据库连接配置（gf gen dao命令生成dao需要）
	TableArr           []string                 //当前数据库全部数据表（获取扩展表，中间表等需要）
	Group              string                   //数据库分组
	RemovePrefixCommon string                   //要删除的共有前缀
	RemovePrefixAlone  string                   //要删除的独有前缀
	RemovePrefix       string                   //要删除的前缀
	Table              string                   //表名（原始，包含前缀）
	TableCaseSnake     string                   //表名（蛇形，已去除前缀）
	TableCaseCamel     string                   //表名（大驼峰，已去除前缀）
	TableCaseKebab     string                   //表名（横线，已去除前缀）
	KeyList            []internal.MyGenKey      //索引列表
	FieldList          []myGenField             //字段列表
	FieldListOfDefault []myGenField             //除FieldListOfAfter1和FieldListOfAfter2外，表的其它字段数组。
	FieldListOfAfter1  []myGenField             //最后处理的字段数组（在中间表或扩展表之前处理）
	FieldListOfAfter2  []myGenField             //最后处理的字段数组（在中间表或扩展表之后处理）
	ModuleDirCaseCamel string                   //模块目录（大驼峰，/会被去除）
	ModuleDirCaseKebab string                   //模块目录（横线，/会被保留）
	LogicStructName    string                   //logic层结构体名称，也是权限操作前缀（大驼峰，由ModuleDirCaseCamel+TableCaseCamel组成。命名原因：gf gen service只支持logic单层目录，可能导致service层重名）
	I18nPath           string                   //前端多语言使用
	Handle             struct {                 //需特殊处理的字段
		DefSort struct { //默认排序
			Field string //排序字段
			Order string //排序方式：ASC正序 DESC倒序
		}
		Id struct { //主键列表（无主键时，默认为排除internal.ConfigIdAndLabelExcField过后的第一个字段）。联合主键有多字段，需按顺序存入
			List      []myGenField
			IsPrimary bool //是否主键
		}
		/*
			label列表。sql查询可设为别名label的字段（常用于前端my-select或my-cascader等组件，或用于关联表查询）。按以下优先级存入：
				表名去掉前缀 + Name > 主键去掉ID + Name > 表名最后单词 + Name > Name >
				表名去掉前缀 + Title > 主键去掉ID + Title > 表名最后单词 + Title > Title >
				表名去掉前缀 + Phone > 主键去掉ID + Phone > 表名最后单词 + Phone > Phone >
				表名去掉前缀 + Email > 主键去掉ID + Email > 表名最后单词 + Email > Email >
				表名去掉前缀 + Account > 主键去掉ID + Account > 表名最后单词 + Account > Account >
				表名去掉前缀 + Nickname > 主键去掉ID + Nickname > 表名最后单词 + Nickname > Nickname >
				上面字段都没有时，默认为排除internal.ConfigIdAndLabelExcField过后的第二个字段
		*/
		Label struct {
			List      []myGenField
			IsDefault bool //是否默认。即走到最后一步
		}
		PasswordMap map[string]handlePassword //password|passwd,salt同时存在时，需特殊处理
		Pid         struct {                  //pid和id_path|idPath同时存在时，需特殊处理
			IsCoexist bool     //pid和id_path|idPath同时存在
			Pid       string   //父级字段
			IdPath    string   //ID路径字段
			NamePath  string   //名称路径字段
			Tid       string   //顶级字段
			Level     string   //层级字段
			IsLeaf    string   //叶子字段
			Sort      []string //排序字段列表（当有排序字段时，树状列表对这些字段做正序排序）
			Tpl       struct {
				PidType         string
				PidDefVal       string
				PidGconvMethod  string
				PidJudge        string
				PIdPathDefVal   string
				PidDefValOfView string
				IsLeafDefVal    string
			}
		}
		RelIdMap            map[string]handleRelId //id后缀字段，需特殊处理
		ExtendTableOneList  []handleExtendMiddle   //扩展表（一对一）：表命名：主表名_xxxx，并存在与主表（主键 或 表名去掉前缀 + ID）同名的id后缀字段，且字段设为：非递增主键 或 唯一索引
		ExtendTableManyList []handleExtendMiddle   //扩展表（一对多）：表命名：主表名_xxxx，并存在与主表（主键 或 表名去掉前缀 + ID）同名的id后缀字段，且字段设为：普通索引
		MiddleTableOneList  []handleExtendMiddle   //中间表（一对一）：表命名：主表名_rel_to_xxxx 或 xxxx_rel_of_主表名，同模块时，后面部分可省略独有前缀，并存在至少2个与关联表（主键 或 表名去掉前缀 + ID）同名的id后缀字段。主表的关联字段设为：非递增主键 或 唯一索引
		MiddleTableManyList []handleExtendMiddle   //中间表（一对多）：表命名：主表名_rel_to_xxxx 或 xxxx_rel_of_主表名，同模块时，后面部分可省略独有前缀，并存在至少2个与关联表（主键 或 表名去掉前缀 + ID）同名的id后缀字段。所有表的关联字段设为：联合主键 或 联合唯一索引
		OtherRelTableList   []handleOtherRel       //其它关联表（不含扩展表和中间表）：存在与主表主键（主键 或 表名去掉前缀 + ID）同名的id后缀字段。作用：logic层delete方法生成验证代码；dao层HookDelete方法生成关联删除代码
	}
}

type myGenField struct {
	internal.MyGenField
	IsUnique             bool                           // 是否独立的唯一索引
	FieldType            internal.MyGenFieldType        // 字段类型（数据类型）
	FieldTypePrimary     internal.MyGenFieldTypePrimary // 字段类型（主键类型）
	FieldTypeName        internal.MyGenFieldTypeName    // 字段类型（命名类型）
	FieldCaseSnake       string                         // 字段（蛇形）
	FieldCaseCamel       string                         // 字段（大驼峰）
	FieldCaseSnakeRemove string                         // 字段（蛇形。去除_of_后）
	FieldCaseCamelRemove string                         // 字段（大驼峰。去除_of_后）
	FieldName            string                         // 字段名称。由注释解析出来，前端显示用。符号[\n\r.。:：(（]之前的部分或整个注释，将作为字段名称使用）
	FieldDesc            string                         // 字段说明。由注释解析出来，API文档用。符号[\n\r]换成` `，"增加转义换成\"
	FieldTip             string                         // 字段提示。由注释解析出来，前端提示用。
	StatusList           [][2]string                    // 状态列表。由注释解析出来，前端显示用。多状态之间用[\s,，.。;；]等字符分隔。示例（状态：0待处理 1已处理 2驳回 yes是 no否）
	StatusWhetherI18n    string                         // 前端多语言状态标识。状态只有以下两个状态时才有值：0否 1是 或 0是 1否
	FieldLimitStr        string                         // 字符串字段限制。varchar表示最大长度；char表示长度；
	FieldLimitInt        internal.MyGenFieldLimitInt    // 整数字段限制
	FieldLimitFloat      internal.MyGenFieldLimitFloat  // 浮点数字段限制
	FieldShowLenMax      int                            // 显示长度。公式：汉字个数 + (其它字符个数 / 2)。前端el-select-v2等部分组件生成时，根据该值设置宽度
}

type handlePassword struct {
	IsCoexist      bool   //是否同时存在
	PasswordField  string //密码字段
	PasswordLength string //密码字段长度
	SaltField      string //密码盐字段
	SaltLength     string //密码盐字段长度
}

type handleRelId struct {
	tpl             *myGenTpl
	FieldName       string //字段名称
	IsRedundName    bool   //是否冗余过关联表名称字段
	Suffix          string //关联表字段后缀（原始，大驼峰或蛇形）。字段含[_of_]时，_of_及之后的部分。示例：userIdOfSend对应OfSend；user_id_of_send对应_of_send
	SuffixCaseCamel string //关联表字段后缀（大驼峰）
	SuffixCaseSnake string //关联表字段后缀（蛇形）
}

type handleExtendMiddle struct {
	tplOfTop                 *myGenTpl
	tpl                      *myGenTpl
	TableType                internal.MyGenTableType //表类型。按该字段区分哪种功能表
	RelId                    string                  //关联字段（tplOfTop中的字段名）
	FieldVar                 string                  //字段变量名
	daoPath                  string
	daoTable                 string
	daoTableVar              string       //表变量名
	FieldList                []myGenField //字段数组。除了自增主键，RelId，创建时间，更新时间，软删除等字段外的其它字段，这些字段才会生成代码
	FieldListOfIdSuffix      []myGenField //FieldList中的id后缀字段数组
	FieldListOfOther         []myGenField //FieldList中除id后缀字段外的其它字段数组
	FieldColumnArr           []string
	FieldColumnArrOfIdSuffix []string
	FieldColumnArrOfOther    []string
}

type handleOtherRel struct {
	tplOfTop *myGenTpl
	tpl      *myGenTpl
	RelId    string //关联字段（tpl中的字段名）
	daoPath  string
}

// 创建模板参数
func createTpl(ctx context.Context, option *myGenOption, group, table, removePrefixCommon, removePrefixAlone string, isTop bool, isRelId bool) (tpl *myGenTpl) {
	tpl = &myGenTpl{
		Option:             option,
		Group:              group,
		RemovePrefixCommon: removePrefixCommon,
		RemovePrefixAlone:  removePrefixAlone,
		RemovePrefix:       removePrefixCommon + removePrefixAlone,
		Table:              table,
	}
	tpl.DbHandler = internal.NewMyGenDbHandler(ctx, g.DB(tpl.Group).GetConfig().Type)
	tpl.Link = gconv.String(gconv.Maps(g.Cfg().MustGet(ctx, `database`).Map()[tpl.Group])[0][`link`])
	tpl.TableArr = tpl.DbHandler.GetTableArr(ctx, tpl.Group)
	tpl.KeyList = tpl.DbHandler.GetKeyList(ctx, tpl.Group, tpl.Table)
	tpl.TableCaseSnake = gstr.CaseSnake(strings.Replace(tpl.Table, tpl.RemovePrefix, ``, 1))
	tpl.TableCaseCamel = gstr.CaseCamel(tpl.TableCaseSnake)
	tpl.TableCaseKebab = gstr.CaseKebab(tpl.TableCaseSnake)
	tpl.Handle.DefSort.Field = `id`
	tpl.Handle.DefSort.Order = `DESC`
	tpl.Handle.PasswordMap = map[string]handlePassword{}
	tpl.Handle.RelIdMap = map[string]handleRelId{}
	logicStructName := strings.TrimPrefix(tpl.Table, tpl.RemovePrefixCommon)
	moduleDirCaseCamel := gstr.CaseCamel(logicStructName)
	moduleDirCaseKebab := gstr.CaseKebab(logicStructName)
	if tpl.RemovePrefixAlone != `` {
		moduleDirCaseCamel = gstr.CaseCamel(tpl.RemovePrefixAlone)
		moduleDirCaseKebab = gstr.CaseKebab(strings.TrimSuffix(tpl.RemovePrefixAlone, `_`))
	}
	if tpl.Group != `default` {
		logicStructName = tpl.Group + `_` + logicStructName
		moduleDirCaseCamel = gstr.CaseCamel(tpl.Group) + moduleDirCaseCamel
		moduleDirCaseKebab = gstr.CaseKebab(tpl.Group) + `/` + moduleDirCaseKebab
	}
	tpl.LogicStructName = gstr.CaseCamel(logicStructName)
	tpl.ModuleDirCaseKebab = moduleDirCaseKebab
	tpl.ModuleDirCaseCamel = moduleDirCaseCamel
	tpl.I18nPath = strings.ReplaceAll(moduleDirCaseKebab, `/`, `.`) + `.` + tpl.TableCaseKebab

	fieldListTmp := tpl.DbHandler.GetFieldList(ctx, tpl.Group, tpl.Table)
	tpl.FieldStyle = internal.GetFieldStyle(fieldListTmp)
	fieldList := make([]myGenField, len(fieldListTmp))
	for k, v := range fieldListTmp {
		fieldTmp := myGenField{MyGenField: v}
		fieldTmp.FieldCaseSnake = gstr.CaseSnake(fieldTmp.FieldRaw)
		fieldTmp.FieldCaseCamel = gstr.CaseCamel(fieldTmp.FieldRaw)
		fieldTmp.FieldCaseSnakeRemove, _, _ = strings.Cut(fieldTmp.FieldCaseSnake, `_of_`)
		fieldTmp.FieldCaseCamelRemove = gstr.CaseCamel(fieldTmp.FieldCaseSnakeRemove)

		tmpFieldName := utils.NewRegexp(`[^\n\r\.。:：\(（]*`).FindStringSubmatch(fieldTmp.Comment)
		fieldTmp.FieldName = strings.TrimSpace(tmpFieldName[0])
		fieldTmp.FieldDesc = strings.TrimSpace(gstr.ReplaceByMap(fieldTmp.Comment, map[string]string{"\n": ` `, "\r": ` `, `"`: `\"`}))
		tmpFieldTip := strings.Trim(strings.Replace(fieldTmp.FieldDesc, fieldTmp.FieldName, ``, 1), `.。:： ,，;；`)
		var tmpFieldTipFound bool
		if tmpFieldTip, tmpFieldTipFound = strings.CutPrefix(tmpFieldTip, `(`); tmpFieldTipFound {
			tmpFieldTip = strings.TrimSuffix(tmpFieldTip, `)`)
		}
		if tmpFieldTip, tmpFieldTipFound = strings.CutPrefix(tmpFieldTip, `（`); tmpFieldTipFound {
			tmpFieldTip = strings.TrimSuffix(tmpFieldTip, `）`)
		}
		fieldTmp.FieldTip = gstr.ReplaceByArray(tmpFieldTip, []string{
			`\"`, `"`,
			`}`, `' + "{'}'}" + '`,
			`{"`, `' + "{'{'}" + '"`,
		})

		fieldTmp.FieldShowLenMax = internal.GetShowLen(fieldTmp.FieldName)
		fieldTmp.FieldLimitStr = tpl.DbHandler.GetFieldLimitStr(ctx, v, tpl.Group, tpl.Table)
		fieldTmp.FieldLimitInt = tpl.DbHandler.GetFieldLimitInt(ctx, v, tpl.Group, tpl.Table)
		fieldTmp.FieldLimitFloat = tpl.DbHandler.GetFieldLimitFloat(ctx, v, tpl.Group, tpl.Table)

		/*--------确定字段数据类型 开始--------*/
		fieldTmp.FieldType = tpl.DbHandler.GetFieldType(ctx, v, tpl.Group, tpl.Table)
		/*--------确定字段数据类型 结束--------*/

		/*--------确定字段主键类型 开始--------*/
		for _, key := range tpl.KeyList {
			isContinue := true
			for _, field := range key.FieldList {
				if fieldTmp.FieldRaw == field.FieldRaw {
					isContinue = false
					break
				}
			}
			if isContinue {
				continue
			}
			if key.IsUnique && len(key.FieldList) == 1 {
				fieldTmp.IsUnique = true
			}
			if !key.IsPrimary {
				continue
			}
			if len(key.FieldList) == 1 {
				fieldTmp.FieldTypePrimary = internal.TypePrimary
				if fieldTmp.IsAutoInc {
					fieldTmp.FieldTypePrimary = internal.TypePrimaryAutoInc
				}
			} else {
				fieldTmp.FieldTypePrimary = internal.TypePrimaryMany
				if fieldTmp.IsAutoInc {
					fieldTmp.FieldTypePrimary = internal.TypePrimaryManyAutoInc
				}
			}
		}
		/*--------确定字段主键类型 结束--------*/

		/*--------确定字段命名类型（部分命名类型需做二次确定） 开始--------*/
		fieldSplitArr := strings.Split(fieldTmp.FieldCaseSnakeRemove, `_`)
		fieldPrefix := fieldSplitArr[0]
		fieldSuffix := fieldSplitArr[len(fieldSplitArr)-1]

		if slices.Contains(internal.ConfigFieldNameArrCreated, fieldTmp.FieldCaseCamel) {
			fieldTmp.FieldTypeName = internal.TypeNameCreated
		} else if slices.Contains(internal.ConfigFieldNameArrUpdated, fieldTmp.FieldCaseCamel) {
			fieldTmp.FieldTypeName = internal.TypeNameUpdated
		} else if slices.Contains(internal.ConfigFieldNameArrDeleted, fieldTmp.FieldCaseCamel) {
			fieldTmp.FieldTypeName = internal.TypeNameDeleted
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeInt, internal.TypeIntU, internal.TypeVarchar, internal.TypeChar}, fieldTmp.FieldType) && slices.Contains([]string{`pid`, `tid`}, fieldTmp.FieldRaw) { //pid，且与主键类型相同时（才）有效	//tid，且与主键类型相同，且pid，id_path|idPath同时存在时（才）有效
			fieldTmp.FieldTypeName = internal.TypeNamePid
			if fieldTmp.FieldRaw == `tid` {
				fieldTmp.FieldTypeName = internal.TypeNameTid
			}
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeVarchar, internal.TypeText}, fieldTmp.FieldType) && slices.Contains([]string{`IdPath`, `NamePath`}, fieldTmp.FieldCaseCamel) { //id_path|idPath，且pid同时存在时（才）有效	//name_path|namePath，且pid，id_path|idPath同时存在时（才）有效
			fieldTmp.FieldTypeName = internal.TypeNameIdPath
			if fieldTmp.FieldCaseCamel == `NamePath` {
				fieldTmp.FieldTypeName = internal.TypeNameNamePath
			}
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeInt, internal.TypeIntU, internal.TypeVarchar, internal.TypeChar}, fieldTmp.FieldType) && slices.Contains([]string{`id`}, fieldSuffix) { //id后缀
			if isRelId && !slices.Contains([]internal.MyGenFieldTypePrimary{internal.TypePrimary, internal.TypePrimaryAutoInc, internal.TypePrimaryManyAutoInc}, fieldTmp.FieldTypePrimary) { // 本表id字段不算
				fieldTmp.FieldTypeName = internal.TypeNameIdSuffix

				handleRelIdObj := handleRelId{
					tpl:       tpl.getRelIdTpl(ctx, fieldTmp),
					FieldName: fieldTmp.FieldName,
				}
				if strings.ToUpper(gstr.SubStr(handleRelIdObj.FieldName, -2)) == `ID` {
					handleRelIdObj.FieldName = gstr.SubStr(handleRelIdObj.FieldName, 0, -2)
				}
				if _, suffix, found := strings.Cut(fieldTmp.FieldCaseSnake, `_of_`); found {
					handleRelIdObj.SuffixCaseSnake = `_of_` + suffix
					handleRelIdObj.SuffixCaseCamel = gstr.CaseCamel(handleRelIdObj.SuffixCaseSnake)
					handleRelIdObj.Suffix = handleRelIdObj.SuffixCaseSnake
					if fieldTmp.FieldRaw != fieldTmp.FieldCaseSnake {
						handleRelIdObj.Suffix = handleRelIdObj.SuffixCaseCamel
					}
				}
				tpl.Handle.RelIdMap[fieldTmp.FieldRaw] = handleRelIdObj

				if handleRelIdObj.tpl != nil && slices.Contains([]internal.MyGenFieldType{internal.TypeInt, internal.TypeIntU}, fieldTmp.FieldType) && handleRelIdObj.tpl.KeyList[0].FieldList[0].IsAutoInc {
					fieldTmp.FieldLimitInt.Min = `1`
				}
			}
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeInt, internal.TypeIntU, internal.TypeVarchar, internal.TypeChar}, fieldTmp.FieldType) && (slices.Contains([]string{`status`, `type`, `scene`, `method`, `pos`, `position`, `gender`, `currency`}, fieldSuffix) || slices.Contains([]string{`is`}, fieldPrefix)) { //status,type,scene,method,pos,position,gender,currency等后缀	//is_前缀
			isInt := slices.Contains([]internal.MyGenFieldType{internal.TypeInt, internal.TypeIntU}, fieldTmp.FieldType)
			fieldTmp.FieldTypeName = internal.TypeNameStatusSuffix
			if slices.Contains([]string{`is`}, fieldPrefix) {
				fieldTmp.FieldTypeName = internal.TypeNameIsPrefix
				if fieldTmp.FieldCaseCamel == `IsLeaf` && isInt { //is_leaf|isLeaf，且pid，id_path|idPath同时存在时（才）有效
					fieldTmp.FieldTypeName = internal.TypeNameIsLeaf
				}
			}
			fieldTmp.StatusList = internal.GetStatusList(fieldTmp.FieldTip, !isInt)
			isChangeType := fieldTmp.FieldLimitInt.Size > 1 && isInt
			minInt := 0
			maxInt := 0
			statusStr := ``
			for _, status := range fieldTmp.StatusList {
				if isChangeType {
					num := gconv.Int(status[0])
					minInt = min(minInt, num)
					maxInt = max(maxInt, num)
				}
				statusStr += status[0] + status[1]
				showLen := internal.GetShowLen(status[1])
				if showLen > fieldTmp.FieldShowLenMax {
					fieldTmp.FieldShowLenMax = showLen
				}
			}
			if isChangeType {
				switch {
				case /* fieldTmp.FieldType == internal.TypeIntU && */ minInt >= 0 && maxInt <= 255:
					fieldTmp.FieldLimitInt.Type = `uint8`
				case /* fieldTmp.FieldType == internal.TypeInt && */ minInt >= -128 && maxInt <= 127:
					fieldTmp.FieldLimitInt.Type = `int8`
				}
			}
			if isInt {
				switch statusStr {
				case `0否1是`, `1是0否`:
					fieldTmp.StatusWhetherI18n = `common.status.whether`
				case `1否0是`, `0是1否`:
					fieldTmp.StatusWhetherI18n = `common.status.whetherConv`
				}
			}
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeVarchar, internal.TypeText, internal.TypeJson}, fieldTmp.FieldType) && (slices.Contains([]string{`icon`, `cover`, `avatar`, `img`, `image`}, fieldSuffix) || gstr.SubStr(fieldTmp.FieldCaseCamelRemove, -7) == `ImgList` || gstr.SubStr(fieldTmp.FieldCaseCamelRemove, -6) == `ImgArr` || gstr.SubStr(fieldTmp.FieldCaseCamelRemove, -9) == `ImageList` || gstr.SubStr(fieldTmp.FieldCaseCamelRemove, -8) == `ImageArr`) { //icon,cover,avatar,img,img_list,imgList,img_arr,imgArr,image,image_list,imageList,image_arr,imageArr等后缀
			fieldTmp.FieldTypeName = internal.TypeNameImageSuffix
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeVarchar, internal.TypeText, internal.TypeJson}, fieldTmp.FieldType) && (slices.Contains([]string{`video`}, fieldSuffix) || gstr.SubStr(fieldTmp.FieldCaseCamelRemove, -9) == `VideoList` || gstr.SubStr(fieldTmp.FieldCaseCamelRemove, -8) == `VideoArr`) { //video,video_list,videoList,video_arr,videoArr等后缀
			fieldTmp.FieldTypeName = internal.TypeNameVideoSuffix
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeVarchar, internal.TypeText, internal.TypeJson}, fieldTmp.FieldType) && (slices.Contains([]string{`audio`}, fieldSuffix) || gstr.SubStr(fieldTmp.FieldCaseCamelRemove, -9) == `AudioList` || gstr.SubStr(fieldTmp.FieldCaseCamelRemove, -8) == `AudioArr`) { //audio,audio_list,audioList,audio_arr,audioArr等后缀
			fieldTmp.FieldTypeName = internal.TypeNameAudioSuffix
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeVarchar, internal.TypeText, internal.TypeJson}, fieldTmp.FieldType) && (slices.Contains([]string{`file`}, fieldSuffix) || gstr.SubStr(fieldTmp.FieldCaseCamelRemove, -9) == `FileList` || gstr.SubStr(fieldTmp.FieldCaseCamelRemove, -8) == `FileArr`) { //file,file_list,fileList,file_arr,fileArr等后缀
			fieldTmp.FieldTypeName = internal.TypeNameFileSuffix
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeVarchar, internal.TypeText, internal.TypeJson}, fieldTmp.FieldType) && slices.Contains([]string{`list`, `arr`}, fieldSuffix) { //list,arr等后缀
			fieldTmp.FieldTypeName = internal.TypeNameArrSuffix
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeVarchar, internal.TypeText}, fieldTmp.FieldType) && slices.Contains([]string{`remark`, `desc`, `msg`, `message`, `intro`, `content`}, fieldSuffix) { //remark,desc,msg,message,intro,content后缀
			fieldTmp.FieldTypeName = internal.TypeNameRemarkSuffix
		} else if fieldTmp.FieldType == internal.TypeVarchar { //varchar类型
			if slices.Contains([]string{`name`, `title`}, fieldSuffix) { //name,title后缀
				fieldTmp.FieldTypeName = internal.TypeNameNameSuffix
			} else if slices.Contains([]string{`code`}, fieldSuffix) { //code后缀
				fieldTmp.FieldTypeName = internal.TypeNameCodeSuffix
			} else if slices.Contains([]string{`account`}, fieldSuffix) { //account后缀
				fieldTmp.FieldTypeName = internal.TypeNameAccountSuffix
			} else if slices.Contains([]string{`phone`, `mobile`}, fieldSuffix) { //phone,mobile后缀
				fieldTmp.FieldTypeName = internal.TypeNamePhoneSuffix
			} else if slices.Contains([]string{`email`}, fieldSuffix) { //email后缀
				fieldTmp.FieldTypeName = internal.TypeNameEmailSuffix
			} else if slices.Contains([]string{`url`, `link`}, fieldSuffix) { //url,link后缀
				fieldTmp.FieldTypeName = internal.TypeNameUrlSuffix
			} else if slices.Contains([]string{`ip`}, fieldSuffix) { //IP后缀
				fieldTmp.FieldTypeName = internal.TypeNameIpSuffix
			} else if slices.Contains([]string{`color`}, fieldSuffix) { //color后缀
				fieldTmp.FieldTypeName = internal.TypeNameColorSuffix
			}
		} else if fieldTmp.FieldType == internal.TypeChar { //char类型
			if slices.Contains([]string{`password`, `passwd`}, fieldSuffix) && fieldTmp.FieldLimitStr == `32` { //password,passwd后缀
				fieldTmp.FieldTypeName = internal.TypeNamePasswordSuffix

				passwordMapKey := internal.GetHandlePasswordMapKey(fieldTmp.FieldRaw)
				handlePasswordObj, ok := tpl.Handle.PasswordMap[passwordMapKey]
				if ok {
					handlePasswordObj.PasswordField = fieldTmp.FieldRaw
					handlePasswordObj.PasswordLength = fieldTmp.FieldLimitStr
				} else {
					handlePasswordObj = handlePassword{
						PasswordField:  fieldTmp.FieldRaw,
						PasswordLength: fieldTmp.FieldLimitStr,
					}
				}
				tpl.Handle.PasswordMap[passwordMapKey] = handlePasswordObj
			} else if slices.Contains([]string{`salt`}, fieldSuffix) { //salt后缀，且对应的password,passwd后缀存在时（才）有效
				fieldTmp.FieldTypeName = internal.TypeNameSaltSuffix

				passwordMapKey := internal.GetHandlePasswordMapKey(fieldTmp.FieldRaw)
				handlePasswordObj, ok := tpl.Handle.PasswordMap[passwordMapKey]
				if ok {
					handlePasswordObj.SaltField = fieldTmp.FieldRaw
					handlePasswordObj.SaltLength = fieldTmp.FieldLimitStr
				} else {
					handlePasswordObj = handlePassword{
						SaltField:  fieldTmp.FieldRaw,
						SaltLength: fieldTmp.FieldLimitStr,
					}
				}
				tpl.Handle.PasswordMap[passwordMapKey] = handlePasswordObj
			}
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeInt, internal.TypeIntU}, fieldTmp.FieldType) { //int等类型
			if slices.Contains([]string{`sort`, `num`, `number`, `weight`}, fieldSuffix) { //sort,num,number,weight等后缀
				fieldTmp.FieldTypeName = internal.TypeNameSortSuffix
				if fieldSuffix == `sort` {
					tpl.Handle.Pid.Sort = append(tpl.Handle.Pid.Sort, fieldTmp.FieldRaw)
				}
			} else if slices.Contains([]string{`no`, `level`, `rank`}, fieldSuffix) { //no,level,rank等后缀
				fieldTmp.FieldTypeName = internal.TypeNameNoSuffix
				if fieldTmp.FieldRaw == `level` { //level，且pid，id_path|idPath同时存在时（才）有效
					fieldTmp.FieldTypeName = internal.TypeNameLevel
				}
			}
		} else if slices.Contains([]internal.MyGenFieldType{internal.TypeDatetime, internal.TypeTimestamp, internal.TypeDate, internal.TypeTime}, fieldTmp.FieldType) { //类型：datetime或date或timestamp或time
			if slices.Contains([]string{`start`}, fieldPrefix) { //start_前缀
				fieldTmp.FieldTypeName = internal.TypeNameStartPrefix
			} else if slices.Contains([]string{`end`}, fieldPrefix) { //end_前缀
				fieldTmp.FieldTypeName = internal.TypeNameEndPrefix
			}
		}
		/*--------确定字段命名类型（部分命名类型需做二次确定） 结束--------*/

		fieldList[k] = fieldTmp
	}

	/*--------命名类型二次确认的字段 开始--------*/
	var fieldTypeOfId internal.MyGenFieldType
	for _, v := range fieldList {
		if slices.Contains([]internal.MyGenFieldTypePrimary{internal.TypePrimary, internal.TypePrimaryAutoInc}, v.FieldTypePrimary) {
			fieldTypeOfId = v.FieldType
			break
		}
	}

	for k, v := range fieldList {
		switch v.FieldTypeName {
		case internal.TypeNamePid: // pid，且与主键类型相同时（才）有效；	类型：int等类型或varchar或char；
			if v.FieldType != fieldTypeOfId {
				fieldList[k].FieldTypeName = ``
				continue
			}
			tpl.Handle.Pid.Pid = v.FieldRaw
			switch v.FieldType {
			case internal.TypeInt, internal.TypeIntU:
				tpl.Handle.Pid.Tpl.PidType = `int`
				tpl.Handle.Pid.Tpl.PidDefVal = `0`
				tpl.Handle.Pid.Tpl.PidGconvMethod = `Int`
				tpl.Handle.Pid.Tpl.PidJudge = `!= 0`
				tpl.Handle.Pid.Tpl.PIdPathDefVal = "`0`"
				tpl.Handle.Pid.Tpl.PidDefValOfView = ``
				if v.FieldType == internal.TypeIntU {
					tpl.Handle.Pid.Tpl.PidType = `uint`
					tpl.Handle.Pid.Tpl.PidGconvMethod = `Uint`
				}
			default:
				tpl.Handle.Pid.Tpl.PidType = `string`
				tpl.Handle.Pid.Tpl.PidDefVal = "``"
				tpl.Handle.Pid.Tpl.PidGconvMethod = `String`
				tpl.Handle.Pid.Tpl.PidJudge = "!= ``"
				tpl.Handle.Pid.Tpl.PIdPathDefVal = "``"
				tpl.Handle.Pid.Tpl.PidDefValOfView = `, pidDefVal: ''`
			}
		case internal.TypeNameTid: // tid，且与主键类型相同，且pid，id_path|idPath同时存在时（才）有效；	类型：int等类型或varchar或char；
			if v.FieldType != fieldTypeOfId {
				fieldList[k].FieldTypeName = ``
				continue
			}
			tpl.Handle.Pid.Tid = v.FieldRaw
		case internal.TypeNameIsLeaf: // is_leaf|isLeaf，且pid，id_path|idPath同时存在时（才）有效；	类型：int等类型；
			tpl.Handle.Pid.IsLeaf = v.FieldRaw
			tpl.Handle.Pid.Tpl.IsLeafDefVal = gconv.String(v.Default)
		case internal.TypeNameLevel: // level，且pid，id_path|idPath同时存在时（才）有效；	类型：int等类型；
			tpl.Handle.Pid.Level = v.FieldRaw
		case internal.TypeNameNamePath: // name_path|namePath，且pid，id_path|idPath同时存在时（才）有效；	类型：varchar或text；
			tpl.Handle.Pid.NamePath = v.FieldRaw
		case internal.TypeNameIdPath: // id_path|idPath，且pid同时存在时（才）有效；	类型：varchar或text；
			tpl.Handle.Pid.IdPath = v.FieldRaw
		}
	}

	if isTop {
		if tpl.Handle.Pid.Pid != `` && tpl.Handle.Pid.IdPath != `` { //pid和id_path|idPath同时存在时，需特殊处理
			tpl.Handle.Pid.IsCoexist = true
		}
	}

	for k, v := range tpl.Handle.PasswordMap { //password|passwd,salt同时存在时，需特殊处理
		if v.PasswordField != `` && v.SaltField != `` {
			v.IsCoexist = true
			tpl.Handle.PasswordMap[k] = v
		}
	}

	for k, v := range fieldList {
		switch v.FieldTypeName {
		case internal.TypeNameTid: // tid，且与主键类型相同，且pid，id_path|idPath同时存在时（才）有效；	类型：int等类型或varchar或char；
			if !tpl.Handle.Pid.IsCoexist {
				fieldList[k].FieldTypeName = ``
				tpl.Handle.Pid.Tid = ``
			}
		case internal.TypeNameIsLeaf: // is_leaf|isLeaf，且pid，id_path|idPath同时存在时（才）有效；	类型：int等类型；
			if !tpl.Handle.Pid.IsCoexist {
				fieldList[k].FieldTypeName = internal.TypeNameIsPrefix
				tpl.Handle.Pid.IsLeaf = ``
			}
		case internal.TypeNameLevel: // level，且pid，id_path|idPath同时存在时（才）有效；	类型：int等类型；
			if !tpl.Handle.Pid.IsCoexist {
				fieldList[k].FieldTypeName = internal.TypeNameNoSuffix
				tpl.Handle.Pid.Level = ``
			} else {
				fieldList[k].FieldLimitInt.Min = `1`
			}
		case internal.TypeNameNamePath: // name_path|namePath，且pid，id_path|idPath同时存在时（才）有效；	类型：varchar或text；
			if !tpl.Handle.Pid.IsCoexist {
				fieldList[k].FieldTypeName = ``
				tpl.Handle.Pid.NamePath = ``
			}
		case internal.TypeNameIdPath: // id_path|idPath，且pid同时存在时（才）有效；	类型：varchar或text；
			if !tpl.Handle.Pid.IsCoexist {
				fieldList[k].FieldTypeName = ``
				tpl.Handle.Pid.IdPath = ``
			}
		case internal.TypeNameSaltSuffix: // salt后缀，且对应的password,passwd后缀存在时（才）有效；	类型：char；
			passwordMapKey := internal.GetHandlePasswordMapKey(v.FieldRaw)
			if !tpl.Handle.PasswordMap[passwordMapKey].IsCoexist {
				fieldList[k].FieldTypeName = ``
			}
		}
	}
	/*--------命名类型二次确认的字段 结束--------*/

	/*--------需特殊处理的字段解析 开始--------*/
	//主键列表（无主键时，默认为排除internal.ConfigIdAndLabelExcField过后的第一个字段）。联合主键有多字段，需按顺序存入
	for _, key := range tpl.KeyList {
		if !key.IsPrimary {
			continue
		}
		tpl.Handle.Id.IsPrimary = true
		for _, field := range key.FieldList {
			for _, v := range fieldList {
				if v.FieldRaw == field.FieldRaw {
					tpl.Handle.Id.List = append(tpl.Handle.Id.List, v)
					break
				}
			}
		}
		break
	}
	/*
		label列表。sql查询可设为别名label的字段（常用于前端my-select或my-cascader等组件，或用于关联表查询）。按以下优先级存入：
			表名去掉前缀 + Name > 主键去掉ID + Name > 表名最后单词 + Name > Name >
			表名去掉前缀 + Title > 主键去掉ID + Title > 表名最后单词 + Title > Title >
			表名去掉前缀 + Phone > 主键去掉ID + Phone > 表名最后单词 + Phone > Phone >
			表名去掉前缀 + Email > 主键去掉ID + Email > 表名最后单词 + Email > Email >
			表名去掉前缀 + Account > 主键去掉ID + Account > 表名最后单词 + Account > Account >
			表名去掉前缀 + Nickname > 主键去掉ID + Nickname > 表名最后单词 + Nickname > Nickname >
			上面字段都没有时，默认为排除internal.ConfigIdAndLabelExcField过后的第二个字段
	*/
	labelList := []string{}
	labelMap := map[string]struct{}{}
	label := ``
	for _, v := range []string{`Name`, `Title`, `Phone`, `Email`, `Account`, `Nickname`} {
		label = tpl.TableCaseCamel + v
		labelList = append(labelList, label)
		labelMap[label] = struct{}{}
		if len(tpl.Handle.Id.List) == 1 && tpl.Handle.Id.IsPrimary {
			fieldSplitArr := strings.Split(tpl.Handle.Id.List[0].FieldCaseSnake, `_`)
			if fieldSplitArr[len(fieldSplitArr)-1] == `id` {
				label := gstr.SubStr(tpl.Handle.Id.List[0].FieldCaseCamel, 0, -2) + v
				if _, ok := labelMap[label]; !ok {
					labelList = append(labelList, label)
					labelMap[label] = struct{}{}
				}
			}
		}
		if tableCaseSnakeArr := strings.Split(tpl.TableCaseSnake, `_`); len(tableCaseSnakeArr) > 1 {
			label = gstr.CaseCamel(tableCaseSnakeArr[len(tableCaseSnakeArr)-1]) + v
			if _, ok := labelMap[label]; !ok {
				labelList = append(labelList, label)
				labelMap[label] = struct{}{}
			}
		}
		if _, ok := labelMap[v]; !ok {
			labelList = append(labelList, v)
			labelMap[v] = struct{}{}
		}
	}
	for _, v := range labelList {
		for _, item := range fieldList {
			if v == item.FieldCaseCamel && slices.Contains([]internal.MyGenFieldType{internal.TypeVarchar, internal.TypeChar}, item.FieldType) {
				tpl.Handle.Label.List = append(tpl.Handle.Label.List, item)
				break
			}
		}
	}

	if len(tpl.Handle.Id.List) == 0 || len(tpl.Handle.Label.List) == 0 {
		idAndLabelfieldList := []myGenField{}
		for _, v := range fieldList {
			isFind := false
			for _, idAndLabelExcField := range internal.ConfigIdAndLabelExcField {
				if tpl.IsFindField(v, idAndLabelExcField) {
					isFind = true
					break
				}
			}
			if !isFind {
				idAndLabelfieldList = append(idAndLabelfieldList, v)
			}
		}

		if len(tpl.Handle.Id.List) == 0 {
			if len(idAndLabelfieldList) > 0 {
				tpl.Handle.Id.List = append(tpl.Handle.Id.List, idAndLabelfieldList[0])
			} else {
				tpl.Handle.Id.List = append(tpl.Handle.Id.List, fieldList[0])
			}
		}
		if len(tpl.Handle.Label.List) == 0 {
			tpl.Handle.Label.IsDefault = true
			if len(idAndLabelfieldList) > 1 {
				tpl.Handle.Label.List = append(tpl.Handle.Label.List, idAndLabelfieldList[1])
			} else {
				tpl.Handle.Label.List = append(tpl.Handle.Label.List, fieldList[1])
			}
		}
	}

	// 非自增主键，且存在创建时间字段时，按创建时间排序
	isAutoIncPrimary := false
	if tpl.Handle.Id.IsPrimary {
		for _, v := range tpl.Handle.Id.List {
			if isAutoIncPrimary = v.IsAutoInc; isAutoIncPrimary {
				break
			}
		}
	}
	if !isAutoIncPrimary {
		isExistFieldOfJsonText := false //存在大字段时，还是以id字段排序
		createdField := ``
		for _, item := range fieldList {
			if !isExistFieldOfJsonText {
				isExistFieldOfJsonText = slices.Contains([]internal.MyGenFieldType{internal.TypeJson, internal.TypeText}, item.FieldType)
			}
			if item.FieldTypeName == internal.TypeNameCreated {
				createdField = item.FieldRaw
				// break
			}
		}
		if !isExistFieldOfJsonText && createdField != `` {
			tpl.Handle.DefSort.Field = createdField
		}
	}

	//id后缀字段
	for k, v := range tpl.Handle.RelIdMap {
		if v.tpl == nil {
			continue
		}
		for _, item := range fieldList {
			if item.FieldRaw == v.tpl.Handle.Label.List[0].FieldRaw+v.Suffix {
				v.IsRedundName = true
				tpl.Handle.RelIdMap[k] = v
				break
			}
		}
	}

	if isTop {
		tpl.getExtendTable(ctx) //扩展表
		tpl.getMiddleTable(ctx) //中间表
		tpl.getOtherRel(ctx)    //其它关联当前表主键的表（不含当前表的扩展表和中间表）
	}
	/*--------需特殊处理的字段解析 结束--------*/

	tpl.FieldList = fieldList

	afterFieldArr := []string{}
	for _, afterField := range internal.ConfigAfterField2 {
		for _, v := range tpl.FieldList {
			if tpl.IsFindField(v, afterField) && !slices.Contains(afterFieldArr, v.FieldRaw) {
				tpl.FieldListOfAfter2 = append(tpl.FieldListOfAfter2, v)
				afterFieldArr = append(afterFieldArr, v.FieldRaw)
			}
		}
	}
	for _, afterField := range internal.ConfigAfterField1 {
		for _, v := range tpl.FieldList {
			if tpl.IsFindField(v, afterField) && !slices.Contains(afterFieldArr, v.FieldRaw) {
				tpl.FieldListOfAfter1 = append(tpl.FieldListOfAfter1, v)
				afterFieldArr = append(afterFieldArr, v.FieldRaw)
			}
		}
	}
	for _, v := range tpl.FieldList {
		if !slices.Contains(afterFieldArr, v.FieldRaw) {
			tpl.FieldListOfDefault = append(tpl.FieldListOfDefault, v)
		}
	}
	return
}

// 执行gf gen dao命令生成dao文件
func (myGenTplThis *myGenTpl) gfGenDao(isOverwriteDao bool) {
	commandArg := []string{
		`gen`, `dao`,
		`--link`, myGenTplThis.Link,
		`--group`, myGenTplThis.Group,
		`--removePrefix`, myGenTplThis.RemovePrefix,
		`--daoPath`, `dao/` + myGenTplThis.ModuleDirCaseKebab,
		`--doPath`, `model/do/` + myGenTplThis.ModuleDirCaseKebab,
		`--entityPath`, `model/entity/` + myGenTplThis.ModuleDirCaseKebab,
		`--tables`, myGenTplThis.Table,
		`--tplDaoIndexPath`, `manifest/gen/gen_dao_template_dao.txt`,
		`--tplDaoInternalPath`, `manifest/gen/gen_dao_template_dao_internal.txt`,
	}
	if isOverwriteDao {
		commandArg = append(commandArg, `--overwriteDao=true`)
	}
	internal.Command(`表（`+myGenTplThis.Table+`）dao生成`, true, ``, `gf`, commandArg...)
}

// 判断模块名
func (myGenTplThis *myGenTpl) GetModuleName(def string) (moduleName string) {
	moduleName = gstr.CaseSnake(myGenTplThis.ModuleDirCaseCamel)
	if moduleName == `` {
		moduleName = def
	}
	return
}

// 判断字段是否与查找字段匹配
func (myGenTplThis *myGenTpl) IsFindField(field myGenField, find any) (isFind bool) {
	switch val := find.(type) {
	case internal.MyGenFieldTypeName:
		if val == field.FieldTypeName {
			isFind = true
		}
	case internal.MyGenFieldArrOfTypeName:
		if (val.FieldType == 0 || val.FieldType == field.FieldType) &&
			(val.FieldTypeName == `` || val.FieldTypeName == field.FieldTypeName) &&
			(len(val.FieldArr) == 0 || slices.Contains(val.FieldArr, field.FieldRaw)) {
			isFind = true
		}
	}
	return
}

// 判断字段是否与表主键一致
func (myGenTplThis *myGenTpl) IsSamePrimary(isAutoInc bool, fieldTypeRaw, field string) bool {
	if isAutoInc || myGenTplThis.Handle.Id.List[0].FieldTypeRaw != fieldTypeRaw {
		return false
	}
	primaryKeyArr := []string{myGenTplThis.Handle.Id.List[0].FieldCaseSnake}
	if primaryKeyArr[0] == `id` {
		primaryKeyArr = append(primaryKeyArr, strings.TrimPrefix(strings.TrimPrefix(myGenTplThis.Table, myGenTplThis.RemovePrefixCommon), myGenTplThis.RemovePrefixAlone)+`_id`)
	}
	return slices.Contains(primaryKeyArr, gstr.CaseSnake(field))
}

// 获取上次cmd输入值
func (myGenTplThis *myGenTpl) getCmdLogLast(prefix string) (last string) {
	if myGenTplThis.Option.CmdLog.Last != `` {
		if match := utils.NewRegexp(regexp.QuoteMeta(prefix) + `([\S]+)`).FindStringSubmatch(myGenTplThis.Option.CmdLog.Last); len(match) > 0 {
			last = match[1]
		}
	}
	return
}

// 获取id后缀字段关联的表信息
func (myGenTplThis *myGenTpl) getRelIdTpl(ctx context.Context, field myGenField) (relTpl *myGenTpl) {
	tableSuffix := strings.TrimSuffix(field.FieldCaseSnakeRemove, `_id`)

	removePrefixAloneTmp := myGenTplThis.RemovePrefixAlone //moduleDir
	if removePrefixAloneTmp == `` {                        //同模块当主表是user,good等无下划线时，找同模块关联表时，表前缀为：当前主表 + `_`
		removePrefixAloneTmp = strings.TrimPrefix(myGenTplThis.Table, myGenTplThis.RemovePrefixCommon) + `_`
	}
	isSamePrimaryFunc := func(table string) bool {
		tableKeyList := myGenTplThis.DbHandler.GetKeyList(ctx, myGenTplThis.Group, table)
		for _, v := range tableKeyList {
			if v.IsPrimary && len(v.FieldList) == 1 && v.FieldList[0].FieldTypeRaw == field.FieldTypeRaw && slices.Contains([]string{`id`, field.FieldCaseSnakeRemove}, gstr.CaseSnake(v.FieldList[0].FieldRaw)) {
				return true
			}
		}
		return false
	}
	getTableTplFunc := func(table string) (relTpl *myGenTpl) {
		removePrefixCommon := ``
		removePrefixAlone := ``
		if table != `` {
			if strings.HasPrefix(table, myGenTplThis.RemovePrefixCommon) {
				removePrefixCommon = myGenTplThis.RemovePrefixCommon
			}
			if strings.HasPrefix(table, myGenTplThis.RemovePrefix) {
				removePrefixAlone = myGenTplThis.RemovePrefixAlone
			}
			if removePrefixAlone == `` { // 当去掉公共前缀后，还存在分隔符`_`时，第一个分隔符之前的部分设置为removePrefixAlone
				tableRemove := strings.TrimPrefix(table, removePrefixCommon)
				if prefix, _, found := strings.Cut(tableRemove, `_`); found {
					removePrefixAlone = prefix + `_`
				}
			}

			relTpl = createTpl(ctx, myGenTplThis.Option, myGenTplThis.Group, table, removePrefixCommon, removePrefixAlone, false, false)
			relTpl.gfGenDao(false) //dao文件生成
		}
		return
	}

	/*--------确定关联表 开始--------*/
	// 按以下优先级确定关联表
	type mayBe struct {
		table1 string   // 同模块，全部前缀 + 表后缀一致。规则：tpl.RemovePrefix + tableSuffix
		table2 []string // 同模块，全部前缀 + 任意字符_ + 表后缀一致。规则：tpl.RemovePrefix + xx_ + tableSuffix。同时存在多个放弃匹配
		table3 string   // 不同模块，公共前缀 + 表后缀一致。规则：tpl.RemovePrefixCommon + tableSuffix
		table4 string   // 不同模块，表后缀一致。规则：tableSuffix
		table5 []string // 不同模块，任意字符_ + 表后缀一致。规则：xx_ + tableSuffix。同时存在多个放弃匹配
	}
	mayBeObj := mayBe{}
	mayBeObjS := mayBe{} //复数命名表
	for _, v := range myGenTplThis.TableArr {
		if v == myGenTplThis.Table { //自身跳过
			continue
		}
		if strings.Contains(v, `_rel_to_`) || strings.Contains(v, `_rel_of_`) { //中间表跳过
			continue
		}
		if v == myGenTplThis.RemovePrefixCommon+removePrefixAloneTmp+tableSuffix { //关联表在同模块目录下，且表名一致
			if isSamePrimaryFunc(v) {
				mayBeObj.table1 = v
				break
			}
		} else if strings.HasPrefix(v, myGenTplThis.RemovePrefixCommon+removePrefixAloneTmp) && strings.HasSuffix(v, `_`+tableSuffix) { //关联表在同模块目录下，但表后缀一致
			if isSamePrimaryFunc(v) {
				mayBeObj.table2 = append(mayBeObj.table2, v)
			}
		} else if mayBeObj.table3 == `` && v == myGenTplThis.RemovePrefixCommon+tableSuffix { //公共前缀+表名完全一致
			if isSamePrimaryFunc(v) {
				mayBeObj.table3 = v
			}
		} else if mayBeObj.table4 == `` && v == tableSuffix { //表名完全一致
			if isSamePrimaryFunc(v) {
				mayBeObj.table4 = v
			}
		} else if strings.HasSuffix(v, `_`+tableSuffix) { //表后缀一致
			if isSamePrimaryFunc(v) {
				mayBeObj.table5 = append(mayBeObj.table5, v)
			}
		}
		// 复数命名
		tableSuffixS := tableSuffix + `s`
		if mayBeObjS.table1 == `` && v == myGenTplThis.RemovePrefixCommon+removePrefixAloneTmp+tableSuffixS { //关联表在同模块目录下，且表名一致
			if isSamePrimaryFunc(v) {
				mayBeObjS.table1 = v
			}
		} else if strings.HasPrefix(v, myGenTplThis.RemovePrefixCommon+removePrefixAloneTmp) && strings.HasSuffix(v, `_`+tableSuffixS) { //关联表在同模块目录下，但表后缀一致
			if isSamePrimaryFunc(v) {
				mayBeObjS.table2 = append(mayBeObjS.table2, v)
			}
		} else if mayBeObjS.table3 == `` && v == myGenTplThis.RemovePrefixCommon+tableSuffixS { //公共前缀+表名完全一致
			if isSamePrimaryFunc(v) {
				mayBeObjS.table3 = v
			}
		} else if mayBeObjS.table4 == `` && v == tableSuffixS { //表名完全一致
			if isSamePrimaryFunc(v) {
				mayBeObjS.table4 = v
			}
		} else if strings.HasSuffix(v, `_`+tableSuffixS) { //表后缀一致
			if isSamePrimaryFunc(v) {
				mayBeObjS.table5 = append(mayBeObjS.table5, v)
			}
		}
	}

	if mayBeObj.table1 != `` { //同模块存在匹配表，无需再确认其它表
		relTpl = getTableTplFunc(mayBeObj.table1)
		return
	}

	mayBeTableArr := []string{}
	mayBeTableArr = append(mayBeTableArr, mayBeObj.table2...)
	if mayBeObj.table3 != `` {
		mayBeTableArr = append(mayBeTableArr, mayBeObj.table3)
	}
	if mayBeObj.table4 != `` {
		mayBeTableArr = append(mayBeTableArr, mayBeObj.table4)
	}
	mayBeTableArr = append(mayBeTableArr, mayBeObj.table5...)
	//复数命名匹配
	if mayBeObjS.table1 != `` {
		mayBeTableArr = append(mayBeTableArr, mayBeObjS.table1)
	}
	mayBeTableArr = append(mayBeTableArr, mayBeObjS.table2...)
	if mayBeObjS.table3 != `` {
		mayBeTableArr = append(mayBeTableArr, mayBeObjS.table3)
	}
	if mayBeObjS.table4 != `` {
		mayBeTableArr = append(mayBeTableArr, mayBeObjS.table4)
	}
	mayBeTableArr = append(mayBeTableArr, mayBeObjS.table5...)

	if len(mayBeTableArr) == 0 {
		return
	}
	if len(mayBeTableArr) == 1 {
		relTpl = getTableTplFunc(mayBeTableArr[0])
		return
	}
	//当中间表内的id后缀字段匹配不到同模块的表时，增加以下判断
	for _, relStr := range []string{`_rel_of_`, `_rel_to_`} {
		if strings.Contains(myGenTplThis.Table, relStr) {
			for _, v := range mayBeTableArr {
				if strings.Contains(myGenTplThis.Table, relStr+v) { //后面关联表和当前表一样时，无需再确认其它表
					relTpl = getTableTplFunc(v)
					return
				}
			}
		}
	}

	mayBeTableArr = append([]string{`都不匹配`}, mayBeTableArr...)
	cmdLog := fmt.Sprintf(`%s:%s:%s:`, `id后缀字段关联表`, myGenTplThis.Table, field.FieldRaw)
	relTable := myGenTplThis.getCmdLogLast(cmdLog)
	if relTable == `` || !slices.Contains(mayBeTableArr, relTable) {
		scanInfo := append([]any{}, color.HiYellowString(`表(`+myGenTplThis.Table+`)的id后缀字段(`+field.FieldRaw+`)匹配到多个表：`+"\n"))
		for index, mayBeTable := range mayBeTableArr {
			scanInfo = append(scanInfo, color.HiYellowString(`  `+gconv.String(index)+`：`+mayBeTable+"\n"))
		}
		scanInfo = append(scanInfo, color.BlueString(`> 请输入正确的表序号？默认(1)：`))
		indexStr := gcmd.Scan(scanInfo...)
	relTableEnd:
		for {
			index := 1
			if indexStr != `` {
				index = gconv.Int(indexStr)
			}
			if index >= 0 && index < len(mayBeTableArr) {
				relTable = mayBeTableArr[index]
				break relTableEnd
			}
			indexStr = gcmd.Scan(color.BlueString(`> 输入错误，请重新输入？默认(1)：`))
		}
	}
	if relTable != `都不匹配` {
		relTpl = getTableTplFunc(relTable)
	}
	myGenTplThis.Option.CmdLog.RelId = append(myGenTplThis.Option.CmdLog.RelId, fmt.Sprintf(cmdLog+`%s`, relTable))
	return
	/*--------确定关联表 结束--------*/
}

// 创建扩展表和中间表模板参数
func (myGenTplThis *myGenTpl) createExtendMiddleTpl(extendMiddleTpl *myGenTpl, relId string) (handleExtendMiddleObj handleExtendMiddle) {
	extendMiddleTpl.gfGenDao(false) //dao文件生成

	handleExtendMiddleObj = handleExtendMiddle{
		tplOfTop:    myGenTplThis,
		tpl:         extendMiddleTpl,
		RelId:       relId,
		FieldVar:    internal.GetStrByFieldStyle(myGenTplThis.FieldStyle, extendMiddleTpl.TableCaseCamel),
		daoPath:     extendMiddleTpl.TableCaseCamel,
		daoTable:    extendMiddleTpl.TableCaseCamel + `.ParseDbTable(m.GetCtx())`,
		daoTableVar: `table` + extendMiddleTpl.TableCaseCamel,
	}
	if extendMiddleTpl.ModuleDirCaseKebab != myGenTplThis.ModuleDirCaseKebab {
		handleExtendMiddleObj.FieldVar = internal.GetStrByFieldStyle(myGenTplThis.FieldStyle, extendMiddleTpl.ModuleDirCaseCamel+extendMiddleTpl.TableCaseCamel)
		handleExtendMiddleObj.daoPath = `dao` + extendMiddleTpl.ModuleDirCaseCamel + `.` + extendMiddleTpl.TableCaseCamel
		handleExtendMiddleObj.daoTable = `dao` + extendMiddleTpl.ModuleDirCaseCamel + `.` + extendMiddleTpl.TableCaseCamel + `.ParseDbTable(m.GetCtx())`
		if extendMiddleTpl.ModuleDirCaseCamel != extendMiddleTpl.TableCaseCamel {
			handleExtendMiddleObj.daoTableVar = `table` + extendMiddleTpl.ModuleDirCaseCamel + extendMiddleTpl.TableCaseCamel
		}
	}

	fieldArrOfIgnore := []string{relId}
	if extendMiddleTpl.Handle.Id.IsPrimary && len(extendMiddleTpl.Handle.Id.List) == 1 && extendMiddleTpl.Handle.Id.List[0].FieldRaw != relId {
		fieldArrOfIgnore = append(fieldArrOfIgnore, extendMiddleTpl.Handle.Id.List[0].FieldRaw)
	}
	for _, v := range append(extendMiddleTpl.FieldListOfDefault, append(extendMiddleTpl.FieldListOfAfter1, extendMiddleTpl.FieldListOfAfter2...)...) {
		if slices.Contains(fieldArrOfIgnore, v.FieldRaw) || slices.Contains([]internal.MyGenFieldTypeName{internal.TypeNameCreated, internal.TypeNameUpdated, internal.TypeNameDeleted}, v.FieldTypeName) {
			continue
		}
		handleExtendMiddleObj.FieldList = append(handleExtendMiddleObj.FieldList, v)
		if v.FieldTypeName == internal.TypeNameIdSuffix {
			handleExtendMiddleObj.FieldListOfIdSuffix = append(handleExtendMiddleObj.FieldListOfIdSuffix, v)
		} else {
			handleExtendMiddleObj.FieldListOfOther = append(handleExtendMiddleObj.FieldListOfOther, v)
		}
	}
	for _, v := range handleExtendMiddleObj.FieldList {
		handleExtendMiddleObj.FieldColumnArr = append(handleExtendMiddleObj.FieldColumnArr, handleExtendMiddleObj.daoPath+`.Columns().`+v.FieldCaseCamel)
	}
	for _, v := range handleExtendMiddleObj.FieldListOfIdSuffix {
		handleExtendMiddleObj.FieldColumnArrOfIdSuffix = append(handleExtendMiddleObj.FieldColumnArrOfIdSuffix, handleExtendMiddleObj.daoPath+`.Columns().`+v.FieldCaseCamel)
	}
	for _, v := range handleExtendMiddleObj.FieldListOfOther {
		handleExtendMiddleObj.FieldColumnArrOfOther = append(handleExtendMiddleObj.FieldColumnArrOfOther, handleExtendMiddleObj.daoPath+`.Columns().`+v.FieldCaseCamel)
	}
	return
}

// 获取扩展表
func (myGenTplThis *myGenTpl) getExtendTable(ctx context.Context) {
	if len(myGenTplThis.Handle.Id.List) > 1 || !myGenTplThis.Handle.Id.IsPrimary { //联合主键或无主键时，不获取扩展表
		return
	}

	removePrefixCommon := myGenTplThis.RemovePrefixCommon
	removePrefixAlone := myGenTplThis.RemovePrefixAlone
	if removePrefixAlone == `` {
		removePrefixAlone = strings.TrimPrefix(myGenTplThis.Table, removePrefixCommon) + `_`
	}
	for _, v := range myGenTplThis.TableArr {
		if v == myGenTplThis.Table { //自身跳过
			continue
		}
		if strings.Contains(v, `_rel_to_`) || strings.Contains(v, `_rel_of_`) { //中间表跳过
			continue
		}
		if !strings.HasPrefix(v, myGenTplThis.Table+`_`) { // 不符合扩展表命名（主表名_xxxx）的跳过
			continue
		}
		extendTpl := createTpl(ctx, myGenTplThis.Option, myGenTplThis.Group, v, removePrefixCommon, removePrefixAlone, false, true)
		for _, key := range extendTpl.KeyList {
			if len(key.FieldList) != 1 {
				continue
			}
			if !myGenTplThis.IsSamePrimary(key.FieldList[0].IsAutoInc, key.FieldList[0].FieldTypeRaw, key.FieldList[0].FieldRaw) {
				continue
			}
			handleExtendMiddleObj := myGenTplThis.createExtendMiddleTpl(extendTpl, key.FieldList[0].FieldRaw)
			if len(handleExtendMiddleObj.FieldList) == 0 { //没有要处理的字段，估计表有问题，不处理
				continue
			}
			if key.IsPrimary { //主键
				if !key.FieldList[0].IsAutoInc { //不自增
					handleExtendMiddleObj.TableType = internal.TableTypeExtendOne
				}
			} else {
				/* // 下方会弹出对话，做人工确认，故存在其它主键时，不再直接跳过
				isExistPrimary := false
				for _, key := range extendTpl.KeyList {
					if key.IsPrimary {
						isExistPrimary = true
						break
					}
				}
				if isExistPrimary { //存在其它主键时，不算做扩展表
					continue
				} */
				if key.IsUnique { //唯一索引
					handleExtendMiddleObj.TableType = internal.TableTypeExtendOne
				} else { //普通索引
					handleExtendMiddleObj.TableType = internal.TableTypeExtendMany
				}
			}

			switch handleExtendMiddleObj.TableType {
			case internal.TableTypeExtendOne:
				cmdLog := fmt.Sprintf(`%s:%s:%s:`, `扩展表(一对一)`, extendTpl.Table, key.FieldList[0].FieldRaw)
				last := myGenTplThis.getCmdLogLast(cmdLog)
				isExtendOne := gconv.Bool(last)
				if last == `` {
					fmt.Println(color.HiYellowString(`因扩展表的命名方式要求，无法百分百确定扩展表，故需手动确认`))
					isExtendOneStr := gcmd.Scan(color.BlueString(`> 表(` + extendTpl.Table + `)疑似为扩展表(一对一)，关联字段(` + key.FieldList[0].FieldRaw + `)，请确认？默认(yes)：`))
				isExtendOneEnd:
					for {
						switch isExtendOneStr {
						case ``, `1`, `yes`:
							isExtendOne = true
							break isExtendOneEnd
						case `0`, `no`:
							isExtendOne = false
							break isExtendOneEnd
						default:
							isExtendOneStr = gcmd.Scan(color.RedString(`    输入错误，请重新输入，表(` + extendTpl.Table + `)疑似为扩展表(一对一)，关联字段(` + key.FieldList[0].FieldRaw + `)，请确认？默认(yes)：`))
						}
					}
				}
				if isExtendOne {
					myGenTplThis.Handle.ExtendTableOneList = append(myGenTplThis.Handle.ExtendTableOneList, handleExtendMiddleObj)
				}
				myGenTplThis.Option.CmdLog.Extend = append(myGenTplThis.Option.CmdLog.Extend, fmt.Sprintf(cmdLog+`%t`, isExtendOne))
			case internal.TableTypeExtendMany:
				cmdLog := fmt.Sprintf(`%s:%s:%s:`, `扩展表(一对多)`, extendTpl.Table, key.FieldList[0].FieldRaw)
				last := myGenTplThis.getCmdLogLast(cmdLog)
				isExtendMany := gconv.Bool(last)
				if last == `` {
					fmt.Println(color.HiYellowString(`因扩展表的命名方式要求，无法百分百确定扩展表，故需手动确认`))
					isExtendManyStr := gcmd.Scan(color.BlueString(`> 表(` + extendTpl.Table + `)疑似为扩展表(一对多)，关联字段(` + key.FieldList[0].FieldRaw + `)，请确认？默认(yes)：`))
				isExtendManyEnd:
					for {
						switch isExtendManyStr {
						case ``, `1`, `yes`:
							isExtendMany = true
							break isExtendManyEnd
						case `0`, `no`:
							isExtendMany = false
							break isExtendManyEnd
						default:
							isExtendManyStr = gcmd.Scan(color.RedString(`    输入错误，请重新输入，表(` + extendTpl.Table + `)疑似为扩展表(一对多)，关联字段(` + key.FieldList[0].FieldRaw + `)，请确认？默认(yes)：`))
						}
					}
				}
				if isExtendMany {
					if len(handleExtendMiddleObj.FieldList) == 1 {
						handleExtendMiddleObj.FieldVar = internal.GetStrByFieldStyle(handleExtendMiddleObj.tplOfTop.FieldStyle, handleExtendMiddleObj.FieldList[0].FieldRaw, ``, `arr`)
					} else {
						handleExtendMiddleObj.FieldVar = internal.GetStrByFieldStyle(handleExtendMiddleObj.tplOfTop.FieldStyle, strings.TrimSuffix(strings.TrimPrefix(gstr.CaseCamelLower(handleExtendMiddleObj.FieldVar), `relTo`), `RelOf`), ``, `list`)
					}
					myGenTplThis.Handle.ExtendTableManyList = append(myGenTplThis.Handle.ExtendTableManyList, handleExtendMiddleObj)
				}
				myGenTplThis.Option.CmdLog.Extend = append(myGenTplThis.Option.CmdLog.Extend, fmt.Sprintf(cmdLog+`%t`, isExtendMany))
			}
			break
		}
	}
}

// 获取中间表
func (myGenTplThis *myGenTpl) getMiddleTable(ctx context.Context) {
	if len(myGenTplThis.Handle.Id.List) > 1 || !myGenTplThis.Handle.Id.IsPrimary { //联合主键或无主键时，不获取中间表
		return
	}

	removePrefixCommon := ``
	removePrefixAlone := ``
	for _, v := range myGenTplThis.TableArr {
		if v == myGenTplThis.Table { //自身跳过
			continue
		}
		if !strings.Contains(v, `_rel_to_`) && !strings.Contains(v, `_rel_of_`) { //不是中间表跳过
			continue
		}
		if strings.Contains(v, `_rel_to_`) {
			if !strings.HasPrefix(v, myGenTplThis.Table+`_rel_to_`) { //不符合中间表_rel_to_命名的跳过
				continue
			}
			removePrefixCommon = myGenTplThis.RemovePrefixCommon
			removePrefixAlone = myGenTplThis.RemovePrefixAlone
			if removePrefixAlone == `` {
				removePrefixAlone = strings.TrimPrefix(myGenTplThis.Table, removePrefixCommon) + `_`
			}
		} else {
			if (myGenTplThis.RemovePrefix != `` && strings.HasPrefix(v, myGenTplThis.RemovePrefix)) || (myGenTplThis.RemovePrefix == `` && strings.HasPrefix(v, myGenTplThis.Table)) { //不符合中间表_rel_of_命名的跳过（同模块）
				if !strings.HasSuffix(v, `_rel_of_`+myGenTplThis.Table) || !strings.HasSuffix(v, `_rel_of_`+strings.Replace(myGenTplThis.Table, myGenTplThis.RemovePrefix, ``, 1)) {
					continue
				}
				removePrefixCommon = myGenTplThis.RemovePrefixCommon
				removePrefixAlone = myGenTplThis.RemovePrefixAlone
				if removePrefixAlone == `` {
					removePrefixAlone = strings.TrimPrefix(myGenTplThis.Table, removePrefixCommon) + `_`
				}
			} else { //不符合中间表_rel_of_命名的跳过（不同模块）
				if !strings.HasSuffix(v, `_rel_of_`+myGenTplThis.Table) {
					continue
				}
				removePrefixCommon = myGenTplThis.RemovePrefixCommon
				if !strings.HasPrefix(v, myGenTplThis.RemovePrefixCommon) {
					removePrefixCommon = ``
				}
				tableRemove := strings.TrimPrefix(v, removePrefixCommon)
				if prefix, _, found := strings.Cut(tableRemove, `_`); found { // 第一个分隔符之前的部分设置为removePrefixAlone
					removePrefixAlone = prefix + `_`
				}
			}
		}

		middleTpl := createTpl(ctx, myGenTplThis.Option, myGenTplThis.Group, v, removePrefixCommon, removePrefixAlone, false, true)
		for _, key := range middleTpl.KeyList {
			if !key.IsUnique { // 必须唯一
				continue
			}
			keyField := ``
			for _, keyFieldTmp := range key.FieldList {
				if myGenTplThis.IsSamePrimary(keyFieldTmp.IsAutoInc, keyFieldTmp.FieldTypeRaw, keyFieldTmp.FieldRaw) {
					keyField = keyFieldTmp.FieldRaw
					break
				}
			}
			if keyField == `` {
				continue
			}
			handleExtendMiddleObj := myGenTplThis.createExtendMiddleTpl(middleTpl, keyField)
			if len(handleExtendMiddleObj.FieldList) == 0 { //没有要处理的字段，估计表有问题，不处理
				continue
			}
			if len(handleExtendMiddleObj.FieldListOfIdSuffix) == 0 { //没有其它表的关联id字段，不是中间表
				continue
			}
			if len(key.FieldList) == 1 {
				if key.IsPrimary { //主键
					if !key.FieldList[0].IsAutoInc { //不自增
						handleExtendMiddleObj.TableType = internal.TableTypeMiddleOne
					}
				} else { //唯一索引
					handleExtendMiddleObj.TableType = internal.TableTypeMiddleOne
				}
			} else {
				isAllId := true
				for _, v := range key.FieldList {
					vArr := strings.Split(gstr.CaseSnake(v.FieldRaw), `_`)
					if vArr[len(vArr)-1] != `id` {
						isAllId = false
					}
				}
				if isAllId { //联合主键 或 联合唯一索引
					handleExtendMiddleObj.TableType = internal.TableTypeMiddleMany
				}
			}

			switch handleExtendMiddleObj.TableType {
			case internal.TableTypeMiddleOne:
				myGenTplThis.Handle.MiddleTableOneList = append(myGenTplThis.Handle.MiddleTableOneList, handleExtendMiddleObj)
			case internal.TableTypeMiddleMany:
				if len(handleExtendMiddleObj.FieldList) == 1 {
					handleExtendMiddleObj.FieldVar = internal.GetStrByFieldStyle(handleExtendMiddleObj.tplOfTop.FieldStyle, handleExtendMiddleObj.FieldList[0].FieldRaw, ``, `arr`)
				} else {
					handleExtendMiddleObj.FieldVar = internal.GetStrByFieldStyle(handleExtendMiddleObj.tplOfTop.FieldStyle, strings.TrimSuffix(strings.TrimPrefix(gstr.CaseCamelLower(handleExtendMiddleObj.FieldVar), `relTo`), `RelOf`), ``, `list`)
				}
				myGenTplThis.Handle.MiddleTableManyList = append(myGenTplThis.Handle.MiddleTableManyList, handleExtendMiddleObj)
			}
			break
		}
	}
}

// 其它关联表（不含扩展表和中间表）
func (myGenTplThis *myGenTpl) getOtherRel(ctx context.Context) {
	if len(myGenTplThis.Handle.Id.List) > 1 || !myGenTplThis.Handle.Id.IsPrimary { //联合主键或无主键时，不获取其它关联表
		return
	}
	if !slices.Contains([]string{`id`, myGenTplThis.TableCaseSnake + `_id`}, myGenTplThis.Handle.Id.List[0].FieldCaseSnake) { //可能是扩展表
		cmdLog := fmt.Sprintf(`%s:`, `继续查找其它关联表`)
		last := myGenTplThis.getCmdLogLast(cmdLog)
		isContinue := gconv.Bool(last)
		if last == `` {
			fmt.Println(color.HiYellowString(`该表主键命名不符合规范，是否继续查找其它关联表（比如是其它表的扩展表时，则无需继续查找），需手动确认`))
			isContinueStr := gcmd.Scan(color.BlueString(`> 是否继续查找其它关联表，请确认？默认(yes)：`))
		isContinueEnd:
			for {
				switch isContinueStr {
				case ``, `1`, `yes`:
					isContinue = true
					break isContinueEnd
				case `0`, `no`:
					isContinue = false
					break isContinueEnd
				default:
					isContinueStr = gcmd.Scan(color.RedString(`    输入错误，请重新输入，是否继续查找其它关联表，请确认？默认(yes)：`))
				}
			}
		}
		myGenTplThis.Option.CmdLog.OtherRel = append(myGenTplThis.Option.CmdLog.OtherRel, fmt.Sprintf(cmdLog+`%t`, isContinue))
		if !isContinue {
			return
		}
	}
	extendMiddleTableArr := []string{}
	for _, v := range myGenTplThis.Handle.ExtendTableOneList {
		extendMiddleTableArr = append(extendMiddleTableArr, v.tpl.Table)
	}
	for _, v := range myGenTplThis.Handle.ExtendTableManyList {
		extendMiddleTableArr = append(extendMiddleTableArr, v.tpl.Table)
	}
	for _, v := range myGenTplThis.Handle.MiddleTableOneList {
		extendMiddleTableArr = append(extendMiddleTableArr, v.tpl.Table)
	}
	for _, v := range myGenTplThis.Handle.MiddleTableManyList {
		extendMiddleTableArr = append(extendMiddleTableArr, v.tpl.Table)
	}

	extendMiddleTableArr = append(extendMiddleTableArr, myGenTplThis.Table) //追加自身
	for _, v := range myGenTplThis.TableArr {
		if slices.Contains(extendMiddleTableArr, v) {
			continue
		}

		removePrefixCommon := myGenTplThis.RemovePrefixCommon
		if !strings.HasPrefix(v, myGenTplThis.RemovePrefixCommon) {
			// continue //不是相同公共前缀跳过
			removePrefixCommon = ``
		}
		tableRemove := strings.TrimPrefix(v, removePrefixCommon)
		removePrefixAlone := ``
		if prefix, _, found := strings.Cut(tableRemove, `_`); found { // 第一个分隔符之前的部分设置为removePrefixAlone
			removePrefixAlone = prefix + `_`
		}
		/* if removePrefixAlone != tpl.RemovePrefixAlone { //不是相同模块跳过
			continue
		} */

		otherRelTpl := createTpl(ctx, myGenTplThis.Option, myGenTplThis.Group, v, removePrefixCommon, removePrefixAlone, false, false)
		for _, field := range otherRelTpl.FieldList {
			if !myGenTplThis.IsSamePrimary(field.IsAutoInc, field.FieldTypeRaw, field.FieldCaseSnakeRemove) {
				continue
			}
			cmdLog := fmt.Sprintf(`%s:%s:%s:`, `其它关联表`, otherRelTpl.Table, field.FieldRaw)
			last := myGenTplThis.getCmdLogLast(cmdLog)
			isOtherRel := gconv.Bool(last)
			if last == `` {
				fmt.Println(color.HiYellowString(`其它关联表（不含扩展表和中间表），需手动确认`))
				isOtherRelStr := gcmd.Scan(color.BlueString(`> 表(` + otherRelTpl.Table + `)疑似为关联表，关联字段(` + field.FieldRaw + `)，请确认？默认(yes)：`))
			isOtherRelEnd:
				for {
					switch isOtherRelStr {
					case ``, `1`, `yes`:
						isOtherRel = true
						break isOtherRelEnd
					case `0`, `no`:
						isOtherRel = false
						break isOtherRelEnd
					default:
						isOtherRelStr = gcmd.Scan(color.RedString(`    输入错误，请重新输入，表(` + otherRelTpl.Table + `)疑似为关联表，关联字段(` + field.FieldRaw + `)，请确认？默认(yes)：`))
					}
				}
			}
			if isOtherRel {
				handleOtherRelObj := handleOtherRel{
					tplOfTop: myGenTplThis,
					tpl:      otherRelTpl,
					RelId:    field.FieldRaw,
					daoPath:  otherRelTpl.TableCaseCamel,
				}
				if handleOtherRelObj.tpl.ModuleDirCaseKebab != handleOtherRelObj.tplOfTop.ModuleDirCaseKebab {
					handleOtherRelObj.daoPath = `dao` + handleOtherRelObj.tpl.ModuleDirCaseCamel + `.` + handleOtherRelObj.tpl.TableCaseCamel
				}
				myGenTplThis.Handle.OtherRelTableList = append(myGenTplThis.Handle.OtherRelTableList, handleOtherRelObj)
			}
			myGenTplThis.Option.CmdLog.OtherRel = append(myGenTplThis.Option.CmdLog.OtherRel, fmt.Sprintf(cmdLog+`%t`, isOtherRel))
			// break //可能有多个字段关联同一个表
		}
	}
}
