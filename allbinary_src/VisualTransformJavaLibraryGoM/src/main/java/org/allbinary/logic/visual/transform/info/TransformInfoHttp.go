/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
 * 
 * By agreeing to this license you and any business entity you represent are
 * legally bound to the AllBinary Open License Version 1 legal agreement.
 * 
 * You may obtain the AllBinary Open License Version 1 legal agreement from
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
 * 
 * Created By: Travis Berthelot
 *  
 */
// Generated Code Do Not Modify

package allbinary

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit

type TransformInfoHttp struct {
    TransformInfo
    LogUtil *LogUtil
    AbContext IAbContext
}

// Implements TransformInfoHttpInterface

// The Java class TransformInfoHttp has subclasses so its variables are this interface
type ITransformInfoHttp interface {
    ITransformInfo
    TransformInfoHttp_() *TransformInfoHttp
    Set(hashMap *HashMap)
    GetWeblisketSession() WeblisketSessionInterface
    GetPageContext() *PageContext
    GetPropertiesHashMap() *HashMap
    GetTemplateFilePath() IAbPath
    GetObjectConfigFilePath() IAbPath
    GetDataFilePath() IAbPath
}

func (this *TransformInfoHttp) TransformInfoHttp_() *TransformInfoHttp {
    return this
}


func (this *TransformInfoHttp) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
}




// Java overloads of new TransformInfoHttp
func NewTransformInfoHttp(args ...any) *TransformInfoHttp {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 3 && Java_IsArg[*HashMap](args[0], pass) && Java_IsArg[*PageContext](args[1], pass) && Java_IsArg[bool](args[2], pass) {
            return NewTransformInfoHttp_1(Java_Arg[*HashMap](args[0]), Java_Arg[*PageContext](args[1]), Java_Arg[bool](args[2]))
        }
        if len(args) == 3 && Java_IsArg[*HttpServletRequest](args[0], pass) && Java_IsArg[*HashMap](args[1], pass) && Java_IsArg[*PageContext](args[2], pass) {
            return NewTransformInfoHttp_2(Java_Arg[*HttpServletRequest](args[0]), Java_Arg[*HashMap](args[1]), Java_Arg[*PageContext](args[2]))
        }
        if len(args) == 3 && Java_IsArg[*HashMap](args[0], pass) && Java_IsArg[*HashMap](args[1], pass) && Java_IsArg[*PageContext](args[2], pass) {
            return NewTransformInfoHttp_3(Java_Arg[*HashMap](args[0]), Java_Arg[*HashMap](args[1]), Java_Arg[*PageContext](args[2]))
        }
        if len(args) == 2 && Java_IsArg[*HashMap](args[0], pass) && Java_IsArg[*PageContext](args[1], pass) {
            return NewTransformInfoHttp_4(Java_Arg[*HashMap](args[0]), Java_Arg[*PageContext](args[1]))
        }
        if len(args) == 1 && Java_IsArg[ITransformInfoHttp](args[0], pass) {
            return NewTransformInfoHttp_5(Java_Arg[ITransformInfoHttp](args[0]))
        }
    }
    panic("No Java overload of new TransformInfoHttp for the arguments")
}
func NewTransformInfoHttp_1(propertiesHashMap *HashMap, pageContext *PageContext, crud bool) *TransformInfoHttp {
    this := &TransformInfoHttp{}
        this.TransformInfo = *NewTransformInfo()
        this.initFields()
        this.AbContext = NewAbContext(propertiesHashMap, pageContext)
        if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEW) {
            this.LogUtil.PutF("Properties HashMap: " + fmt.Sprint(propertiesHashMap), this, "Constructor(HashMap, PageContext, boolean)")
        }
        this.Override(propertiesHashMap)
    return this
}


func NewTransformInfoHttp_2(request *HttpServletRequest, propertiesHashMap *HashMap, pageContext *PageContext) *TransformInfoHttp {
    this := &TransformInfoHttp{}
        this.TransformInfo = *NewTransformInfo()
        this.initFields()
        this.AbContext = NewAbContext(propertiesHashMap, pageContext)
        if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEW) {
            this.LogUtil.PutF("Properties HashMap: " + fmt.Sprint(propertiesHashMap), this, "Constructor(HttpServletRequest, HashMap, PageContext)")
        }
        this.Set(NewRequestParams(func() *HttpServletRequest { value := any(request); if value == nil { var zero *HttpServletRequest; return zero }; return value.(*HttpServletRequest) }()).ToHashMap())
        this.Override(propertiesHashMap)
    return this
}


func NewTransformInfoHttp_3(databaseHashMap *HashMap, propertiesHashMap *HashMap, pageContext *PageContext) *TransformInfoHttp {
    this := &TransformInfoHttp{}
        this.TransformInfo = *NewTransformInfo()
        this.initFields()
        this.AbContext = NewAbContext(propertiesHashMap, pageContext)
        if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEW) {
            this.LogUtil.PutF("Properties HashMap: " + fmt.Sprint(propertiesHashMap), this, "Constructor(HashMap, HashMap, PageContext)")
        }
        this.Set(databaseHashMap)
    return this
}


func NewTransformInfoHttp_4(propertiesHashMap *HashMap, pageContext *PageContext) *TransformInfoHttp {
    this := &TransformInfoHttp{}
        this.TransformInfo = *NewTransformInfo()
        this.initFields()
        this.AbContext = NewAbContext(propertiesHashMap, pageContext)
        if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEW) {
            this.LogUtil.PutF("Properties HashMap: " + fmt.Sprint(propertiesHashMap), this, "Constructor(HashMap, PageContext)")
        }
        this.Set(propertiesHashMap)
    return this
}


func NewTransformInfoHttp_5(parentViewOfThisTransformInfoInterface ITransformInfoHttp) *TransformInfoHttp {
    this := &TransformInfoHttp{}
        this.TransformInfo = *NewTransformInfo()
        this.initFields()
        this.AbContext = NewAbContext(parentViewOfThisTransformInfoInterface.GetPropertiesHashMap(), parentViewOfThisTransformInfoInterface.GetPageContext())
    return this
}


// throws Exception
func (this *TransformInfoHttp) Set(hashMap *HashMap) {
        if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEW) {
            this.LogUtil.PutF("Properties HashMap: " + fmt.Sprint(hashMap), this, "set()")
        }
        var transformInfoData *TransformInfoData = TransformInfoData_GetInstance(); _ = transformInfoData
        this.SetName(func() string { value := any(hashMap.Get(transformInfoData.NAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.SetStoreName(func() string { value := any(hashMap.Get(StoreFrontData_GetInstance().NAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.SetObjectFile(func() string { value := any(hashMap.Get(transformInfoData.OBJECTFILENAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.SetObject(func() string { value := any(hashMap.Get(transformInfoData.OBJECT)); if value == nil { var zero string; return zero }; return value.(string) }())
        var stringValidationUtil *StringValidationUtil = StringValidationUtil_GetInstance(); _ = stringValidationUtil
        var objectConfigString string = func() string { value := any(hashMap.Get(transformInfoData.OBJECTCONFIG)); if value == nil { var zero string; return zero }; return value.(string) }(); _ = objectConfigString
        if stringValidationUtil.IsValidRequired(objectConfigString, 10, AbSqlData_MAXBLOB) {
            this.SetObjectConfig(objectConfigString)
        } else {
            this.SetObjectConfig(fmt.Sprint(NewTransformInfoObjectConfig(this)))
        }
        if !stringValidationUtil.IsEmpty(func() string { value := any(hashMap.Get(transformInfoData.OBJECTCONFIGFILENAME)); if value == nil { var zero string; return zero }; return value.(string) }()) {
            this.SetObjectConfigFile(func() string { value := any(hashMap.Get(transformInfoData.OBJECTCONFIGFILENAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        }
        this.SetTemplateFile(func() string { value := any(hashMap.Get(transformInfoData.TEMPLATEFILENAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.SetTemplate(func() string { value := any(hashMap.Get(transformInfoData.TEMPLATE)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.SetDataFile(func() string { value := any(hashMap.Get(transformInfoData.DATAFILENAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.SetData(func() string { value := any(hashMap.Get(transformInfoData.DATA)); if value == nil { var zero string; return zero }; return value.(string) }())
        if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().TAGHELPERFACTORY) {
            this.LogUtil.PutF(this.Log(), this, "set()")
        }
}


func (this *TransformInfoHttp) GetWeblisketSession() WeblisketSessionInterface {
        return this.AbContext.GetWeblisketSession()
}


func (this *TransformInfoHttp) GetPageContext() *PageContext {
        return this.AbContext.GetPageContext()
}


func (this *TransformInfoHttp) GetPropertiesHashMap() *HashMap {
        return this.AbContext.GetPropertiesHashMap()
}


// throws Exception
func (this *TransformInfoHttp) GetTemplateFilePath() IAbPath {
        return NewAbPath(URLGLOBALS_GetMainPath() + fmt.Sprint(FREEBLISKET_PATH_GLOBALS_GetInstance().XSLPATH), this.GetTemplateFile())
}


// throws Exception
func (this *TransformInfoHttp) GetObjectConfigFilePath() IAbPath {
        return NewAbPath(URLGLOBALS_GetMainPath() + fmt.Sprint(FREEBLISKET_PATH_GLOBALS_GetInstance().XSLPATH), this.GetObjectConfigFile())
}


// throws Exception
func (this *TransformInfoHttp) GetDataFilePath() IAbPath {
        return NewAbPath(URLGLOBALS_GetMainPath() + fmt.Sprint(FREEBLISKET_PATH_GLOBALS_GetInstance().XSLPATH), this.GetDataFile())
}

