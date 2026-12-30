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

type TextItemVisitor struct {
    Visitor
}



func NewTextItemVisitor() *TextItemVisitor {
javaObject := new(TextItemVisitor)
 return JavaInit_NewTextItemVisitor(javaObject, javaObject) }
func JavaInit_NewTextItemVisitor(this *TextItemVisitor, javaSelf any) *TextItemVisitor {
    
    JavaInit_NewVisitor(&this.Visitor, javaSelf)
    return this
}


func (this *TextItemVisitor) Visit(anyType any) any {
        var value string = func() string { value := any(anyType); if value == nil { var zero string; return zero }; return value.(string) }(); _ = value
        if len(value) < 2 {
            return BooleanFactory_GetInstance().TRUE
        } else {
            return BooleanFactory_GetInstance().FALSE
        }
    panic("unreachable")
}

