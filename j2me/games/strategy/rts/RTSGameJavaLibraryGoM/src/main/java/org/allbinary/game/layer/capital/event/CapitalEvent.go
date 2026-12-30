/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2002 AllBinary 
 *  
 * By agreeing to this license you and any business entity you represent are 
 * legally bound to the AllBinary Open License Version 1 legal agreement. 
 *  
 * You may obtain the AllBinary Open License Version 1 legal agreement from 
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository. 
 *  
 * Created By: Travis Berthelot  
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

type CapitalEvent struct {
    AllBinaryEventObject
    Value int
}


func (this *CapitalEvent) initFields() {
    
}


func NewCapitalEvent(anyType any) *CapitalEvent {
javaObject := new(CapitalEvent)
 return JavaInit_NewCapitalEvent(javaObject, javaObject, anyType) }
func JavaInit_NewCapitalEvent(this *CapitalEvent, javaSelf any, anyType any) *CapitalEvent {
    
        JavaInit_NewAllBinaryEventObject(&this.AllBinaryEventObject, javaSelf, anyType)
        this.initFields()
    return this
}


func (this *CapitalEvent) ToString() string {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append("CapitalEvent: Value: \n")
        stringBuffer.Appendint(this.GetValue())
        return JavaDesktopString(stringBuffer)
}

func (this *CapitalEvent) String() string {
    return this.ToString()
}


func (this *CapitalEvent) GetValue() int {
        return this.Value
}


func (this *CapitalEvent) SetValue(value int) {
        this.Value = value
}
