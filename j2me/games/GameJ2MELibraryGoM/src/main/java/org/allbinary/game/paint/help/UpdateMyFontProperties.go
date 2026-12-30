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

type UpdateMyFontProperties struct {
    ActionStringArray []string
    KeymappingBeginWidthArray []int
    ActionStringDeltaXArray []int
    InputDeltaXArray [][]int
    SepArray [][]string
    SepWidthArray [][]int
    CharHeight int
}


func (this *UpdateMyFontProperties) initFields() {
    this.ActionStringArray = StringUtil_GetInstance().GetArrayInstance()
    this.KeymappingBeginWidthArray = NullUtil_GetInstance().NULL_INT_ARRAY
    this.ActionStringDeltaXArray = NullUtil_GetInstance().NULL_INT_ARRAY
    this.InputDeltaXArray = NullUtil_GetInstance().NULL_INT_ARRAY_ARRAY
    this.SepArray = StringUtil_GetInstance().ONE_EMPTY_STRING_ARRAY_OF_ARRAYS
    this.SepWidthArray = NullUtil_GetInstance().NULL_INT_ARRAY_ARRAY
    
}

func NewUpdateMyFontProperties() *UpdateMyFontProperties {
javaObject := new(UpdateMyFontProperties)
 return JavaInit_NewUpdateMyFontProperties(javaObject, javaObject) }
func JavaInit_NewUpdateMyFontProperties(this *UpdateMyFontProperties, javaSelf any) *UpdateMyFontProperties {
    
    this.initFields()
    return this
}
