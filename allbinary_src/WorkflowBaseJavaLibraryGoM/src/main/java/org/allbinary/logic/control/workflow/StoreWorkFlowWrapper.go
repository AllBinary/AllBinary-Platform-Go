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

type StoreWorkFlowWrapper struct {
    WorkFlowWrapper
    LogUtil *LogUtil
}


func (this *StoreWorkFlowWrapper) initFields() {
    this.LogUtil = LogUtil_GetInstance()
}


func NewStoreWorkFlowWrapper(anyType any) *StoreWorkFlowWrapper {
    this := &StoreWorkFlowWrapper{}
        this.WorkFlowWrapper = *NewWorkFlowWrapper(anyType)
        this.initFields()
    return this
}


// throws Exception
func (this *StoreWorkFlowWrapper) GetStoreName() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            var error_ string = "Reflection Exception"; _ = error_
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLTAGSERROR) {
                var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
                this.LogUtil.Put(commonStrings.EXCEPTION, this, "getStoreName()", e)
            }
            panic(errors.New(fmt.Sprint(error_)))
                }
            }()
            var helperClass reflect.Type = reflect.TypeOf(this.GetWorkFlowObject()); _ = helperClass
            var method *Method = helperClass.GetMethod("getStoreName", nil); _ = method
            var result string = func() string { value := any(method.Invoke(this.GetWorkFlowObject(), nil)); if value == nil { var zero string; return zero }; return value.(string) }(); _ = result
            tryControl1, tryResult1 = 1, result; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}

