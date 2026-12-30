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

type InputMappingEvent struct {
    AllBinaryEventObject
    InputToGameKeyMapping *InputToGameKeyMapping
}


func (this *InputMappingEvent) initFields() {
    this.InputToGameKeyMapping = InputToGameKeyMapping_GetNullInstance()
}


func NewInputMappingEvent(anyType any) *InputMappingEvent {
javaObject := new(InputMappingEvent)
 return JavaInit_NewInputMappingEvent(javaObject, javaObject, anyType) }
func JavaInit_NewInputMappingEvent(this *InputMappingEvent, javaSelf any, anyType any) *InputMappingEvent {
    
        JavaInit_NewAllBinaryEventObject(&this.AllBinaryEventObject, javaSelf, anyType)
        this.initFields()
    return this
}


func (this *InputMappingEvent) SetInputToGameKeyMapping(inputToGameKeyMapping *InputToGameKeyMapping) {
        this.InputToGameKeyMapping = inputToGameKeyMapping
}


func (this *InputMappingEvent) GetInputToGameKeyMapping() *InputToGameKeyMapping {
        return this.InputToGameKeyMapping
}

