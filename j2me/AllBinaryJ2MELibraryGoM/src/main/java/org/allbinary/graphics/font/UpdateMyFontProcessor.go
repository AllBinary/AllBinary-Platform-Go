/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type UpdateMyFontProcessor struct {
    MyFontProcessor
    UpdateMeasurementProcessor UpdateMyFontInterface
}


func (this *UpdateMyFontProcessor) initFields() {
    
}


func NewUpdateMyFontProcessor(keyValueDrawCharArray UpdateMyFontInterface) *UpdateMyFontProcessor {
keyValueDrawCharArray = JavaDesktopDynamic(keyValueDrawCharArray)

javaObject := new(UpdateMyFontProcessor)
 return JavaInit_NewUpdateMyFontProcessor(javaObject, javaObject, keyValueDrawCharArray) }
func JavaInit_NewUpdateMyFontProcessor(this *UpdateMyFontProcessor, javaSelf any, keyValueDrawCharArray UpdateMyFontInterface) *UpdateMyFontProcessor {
keyValueDrawCharArray = JavaDesktopDynamic(keyValueDrawCharArray)

    
    JavaInit_NewMyFontProcessor(&this.MyFontProcessor, javaSelf)
    this.initFields()
        this.UpdateMeasurementProcessor = keyValueDrawCharArray
    return this
}


func (this *UpdateMyFontProcessor) Process(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        this.UpdateMeasurementProcessor.UpdateMeasurement(graphics)
}

