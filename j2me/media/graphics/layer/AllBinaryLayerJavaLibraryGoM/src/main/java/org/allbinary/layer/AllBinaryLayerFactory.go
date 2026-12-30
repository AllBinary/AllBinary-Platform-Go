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

type AllBinaryLayerFactory struct {
    Rectangle *Rectangle
}

// Implements AllBinaryLayerFactoryInterface


func (this *AllBinaryLayerFactory) initFields() {
    
}


func NewAllBinaryLayerFactory(rectangle *Rectangle) *AllBinaryLayerFactory {
javaObject := new(AllBinaryLayerFactory)
 return JavaInit_NewAllBinaryLayerFactory(javaObject, javaObject, rectangle) }
func JavaInit_NewAllBinaryLayerFactory(this *AllBinaryLayerFactory, javaSelf any, rectangle *Rectangle) *AllBinaryLayerFactory {
    
    this.initFields()
        this.Rectangle = rectangle
    return this
}


func (this *AllBinaryLayerFactory) GetInstance() IAllBinaryLayer {
        return NewAllBinaryLayer(StringUtil_GetInstance().EMPTY_STRING, this.Rectangle, ViewPosition_GetInstanceD())
}

