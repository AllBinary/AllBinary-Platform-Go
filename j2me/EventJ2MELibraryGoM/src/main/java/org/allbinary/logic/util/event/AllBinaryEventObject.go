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

type AllBinaryEventObject struct {
javaDesktopSelf any

    Source any
}

// The Java class AllBinaryEventObject has subclasses so its variables are this interface
type IAllBinaryEventObject interface {
    AllBinaryEventObject_() *AllBinaryEventObject
    GetSource() any
    SetSource(source any)
}

func (this *AllBinaryEventObject) AllBinaryEventObject_() *AllBinaryEventObject {
    return this
}

var AllBinaryEventObject_NULL_EVENT IAllBinaryEventObject 

func (this *AllBinaryEventObject) initFields() {
    
}


func NewAllBinaryEventObject(anyType any) *AllBinaryEventObject {
javaObject := new(AllBinaryEventObject)
 return JavaInit_NewAllBinaryEventObject(javaObject, javaObject, anyType) }
func JavaInit_NewAllBinaryEventObject(this *AllBinaryEventObject, javaSelf any, anyType any) *AllBinaryEventObject {
this.javaDesktopSelf = javaSelf

AllBinaryEventObject_EnsureInitialized()

    
    this.initFields()
        this.Source = anyType
    return this
}


func (this *AllBinaryEventObject) GetSource() any {
        return this.Source
}


func (this *AllBinaryEventObject) SetSource(source any) {
        this.Source = source
}


var AllBinaryEventObject_classInit JavaClassInit
func AllBinaryEventObject_EnsureInitialized() {
AllBinaryEventObject_classInit.Ensure(func() {
AllBinaryEventObject_NULL_EVENT = NewAllBinaryEventObject(NullUtil_GetInstance().NULL_OBJECT)
})
}
func AllBinaryEventObject_NULL_EVENT_Access() *IAllBinaryEventObject { AllBinaryEventObject_EnsureInitialized(); return &AllBinaryEventObject_NULL_EVENT }

func (this *AllBinaryEventObject) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *AllBinaryEventObject) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
