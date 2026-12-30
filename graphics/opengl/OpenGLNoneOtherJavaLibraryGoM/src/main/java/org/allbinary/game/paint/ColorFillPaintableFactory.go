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

type ColorFillPaintableFactory struct {
}

var ColorFillPaintableFactory_Instance *ColorFillPaintableFactory 

func NewColorFillPaintableFactory() *ColorFillPaintableFactory {
javaObject := new(ColorFillPaintableFactory)
 return JavaInit_NewColorFillPaintableFactory(javaObject, javaObject) }
func JavaInit_NewColorFillPaintableFactory(this *ColorFillPaintableFactory, javaSelf any) *ColorFillPaintableFactory {
ColorFillPaintableFactory_EnsureInitialized()

    
    return this
}


func ColorFillPaintableFactory_GetInstance() *ColorFillPaintableFactory {
ColorFillPaintableFactory_EnsureInitialized()

        return (*ColorFillPaintableFactory_Instance_Access())
}


func (this *ColorFillPaintableFactory) GetInstance(basicColor *BasicColor, forThreedCanvas bool) IColorFillBasePaintable {
        var operatingSystem IGenericOperatingSystem = OperatingSystemFactory_GetInstance().GetOperatingSystemInstance(); _ = operatingSystem
        if operatingSystem.IsOverScan() {
            return NewOverScanColorFillPaintable(basicColor)
        } else {
            return NewColorFillPaintable(basicColor)
        }
    panic("unreachable")
}


var ColorFillPaintableFactory_classInit JavaClassInit
func ColorFillPaintableFactory_EnsureInitialized() {
ColorFillPaintableFactory_classInit.Ensure(func() {
ColorFillPaintableFactory_Instance = NewColorFillPaintableFactory()
})
}
func ColorFillPaintableFactory_Instance_Access() **ColorFillPaintableFactory { ColorFillPaintableFactory_EnsureInitialized(); return &ColorFillPaintableFactory_Instance }
