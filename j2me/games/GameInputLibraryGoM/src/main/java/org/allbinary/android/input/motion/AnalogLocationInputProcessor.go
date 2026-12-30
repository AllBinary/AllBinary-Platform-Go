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

type AnalogLocationInputProcessor struct {
javaDesktopSelf any

}

// The Java class AnalogLocationInputProcessor has subclasses so its variables are this interface
type IAnalogLocationInputProcessor interface {
    AnalogLocationInputProcessor_() *AnalogLocationInputProcessor
    Process(allbinaryLayerManager IAllBinaryLayerManager, analogLocationInput *AnalogLocationInput)
}

func (this *AnalogLocationInputProcessor) AnalogLocationInputProcessor_() *AnalogLocationInputProcessor {
    return this
}


func NewAnalogLocationInputProcessor() *AnalogLocationInputProcessor {
javaObject := new(AnalogLocationInputProcessor)
 return JavaInit_NewAnalogLocationInputProcessor(javaObject, javaObject) }
func JavaInit_NewAnalogLocationInputProcessor(this *AnalogLocationInputProcessor, javaSelf any) *AnalogLocationInputProcessor {
this.javaDesktopSelf = javaSelf

    
    return this
}


func (this *AnalogLocationInputProcessor) Process(allbinaryLayerManager IAllBinaryLayerManager, analogLocationInput *AnalogLocationInput) {
allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

}


func (this *AnalogLocationInputProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *AnalogLocationInputProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
