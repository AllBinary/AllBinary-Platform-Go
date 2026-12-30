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

type ScrollMapEvent struct {
    AllBinaryEventObject
    Dx int
    Dy int
}


func (this *ScrollMapEvent) initFields() {
    
    
}


func NewScrollMapEvent(anyType any) *ScrollMapEvent {
javaObject := new(ScrollMapEvent)
 return JavaInit_NewScrollMapEvent(javaObject, javaObject, anyType) }
func JavaInit_NewScrollMapEvent(this *ScrollMapEvent, javaSelf any, anyType any) *ScrollMapEvent {
    
        JavaInit_NewAllBinaryEventObject(&this.AllBinaryEventObject, javaSelf, anyType)
        this.initFields()
    return this
}


func (this *ScrollMapEvent) SetDx(dx int) {
        this.Dx = dx
}


func (this *ScrollMapEvent) GetDx() int {
        return this.Dx
}


func (this *ScrollMapEvent) SetDy(dy int) {
        this.Dy = dy
}


func (this *ScrollMapEvent) GetDy() int {
        return this.Dy
}


func (this *ScrollMapEvent) SetDxDy(dx int, dy int) {
        this.Dx = dx
        this.Dy = dy
}

