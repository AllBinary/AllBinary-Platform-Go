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

type InsertGenericBodyValidationView struct {
    GenericBodyCustomizerView
    LogUtil *LogUtil
}

// Implements ValidationComponentInterface


func (this *InsertGenericBodyValidationView) initFields() {
    this.LogUtil = LogUtil_GetInstance()
}


func NewInsertGenericBodyValidationView(transformInfoInterface TransformInfoInterface) *InsertGenericBodyValidationView {
    this := &InsertGenericBodyValidationView{}
        this.GenericBodyCustomizerView = *NewGenericBodyCustomizerView(transformInfoInterface)
        this.initFields()
        var requestHashMap *HashMap = NewRequestParams(this.GetPageContext()).ToHashMap(); _ = requestHashMap
        this.Body = NewGenericBodyValidation(requestHashMap)
    return this
}


// throws Exception
func (this *InsertGenericBodyValidationView) ToXmlDoc() *Document {
        return nil
}


func (this *InsertGenericBodyValidationView) IsValid() bool {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 bool) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEWERROR) {
                this.LogUtil.Put("Failed to validate", this, this.CommonStrings.IS_VALID, e)
            }
            tryControl1, tryResult1 = 1, false; return
                }
            }()
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEW) {
                this.LogUtil.PutF("Started Validation", this, this.CommonStrings.IS_VALID)
            }
            var isValid bool = this.Body.IsValid(); _ = isValid
            if isValid == true {
                CustomizerUtil_GetInstance().Insert(this.GetTransformInfoInterface(), func() DomNodeInterface { value := any(this.Body); if value == nil { var zero DomNodeInterface; return zero }; return value.(DomNodeInterface) }())
            }
            tryControl1, tryResult1 = 1, isValid; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


func (this *InsertGenericBodyValidationView) ValidationInfo() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEWERROR) {
                this.LogUtil.Put("Failed to generate validation error info", this, "validationInfo()", e)
            }
            tryControl1, tryResult1 = 1, "Error Getting Validation Info"; return
                }
            }()
            var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
            stringBuffer.Append(this.Body.ValidationInfo())
            tryControl1, tryResult1 = 1, fmt.Sprint(stringBuffer); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


func (this *InsertGenericBodyValidationView) ToValidationInfoDoc() *Document {
        return nil
}


func (this *InsertGenericBodyValidationView) ToValidationInfoNode(document *Document) *Node {
        return nil
}


// throws Exception
func (this *InsertGenericBodyValidationView) View() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().TAGHELPERERROR) {
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "view()", e)
            }
            panic(e)
                }
            }()
            tryControl1, tryResult1 = 1, StoreCustomizerComponentUtil_GetInstance().Generate(this.AbeClientInformation, this.GetTransformInfoInterface()).(string); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


// throws Exception
func (this *InsertGenericBodyValidationView) GetTransformInfoInterface() TransformInfoInterface {
        return this.GenericBodyCustomizerView.GetTransformInfoInterface()
}

