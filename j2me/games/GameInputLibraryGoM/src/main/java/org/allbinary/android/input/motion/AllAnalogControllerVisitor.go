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

type AllAnalogControllerVisitor struct {
    AnalogControllerVisitor
}


func NewAllAnalogControllerVisitor() *AllAnalogControllerVisitor {
javaObject := new(AllAnalogControllerVisitor)
 return JavaInit_NewAllAnalogControllerVisitor(javaObject, javaObject) }
func JavaInit_NewAllAnalogControllerVisitor(this *AllAnalogControllerVisitor, javaSelf any) *AllAnalogControllerVisitor {
    
    JavaInit_NewAnalogControllerVisitor(&this.AnalogControllerVisitor, javaSelf)
    return this
}


func (this *AllAnalogControllerVisitor) Process(allbinaryLayerManager IAllBinaryLayerManager, analogLocationInputProcessor IAnalogLocationInputProcessor) {
allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

analogLocationInputProcessor = JavaDesktopDynamic(analogLocationInputProcessor)

        var analogLocationInputList IBasicArrayList = AnalogLocationInputFactory_GetInstance().GetList(); _ = analogLocationInputList
        var analogLocationInput *AnalogLocationInput; _ = analogLocationInput
        for index := int(analogLocationInputList.Size() - 1); index >= 0; index-- {
            analogLocationInput = func() *AnalogLocationInput { value := any(analogLocationInputList.Get(index)); if value == nil { var zero *AnalogLocationInput; return zero }; return value.(*AnalogLocationInput) }()
            analogLocationInputProcessor.Process(allbinaryLayerManager, analogLocationInput)
        }
}

