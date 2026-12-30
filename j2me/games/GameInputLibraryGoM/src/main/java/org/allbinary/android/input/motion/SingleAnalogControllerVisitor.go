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

type SingleAnalogControllerVisitor struct {
    AnalogControllerVisitor
    PlayerInputId int
}


func (this *SingleAnalogControllerVisitor) initFields() {
    
}


func NewSingleAnalogControllerVisitor(playerInputId int) *SingleAnalogControllerVisitor {
javaObject := new(SingleAnalogControllerVisitor)
 return JavaInit_NewSingleAnalogControllerVisitor(javaObject, javaObject, playerInputId) }
func JavaInit_NewSingleAnalogControllerVisitor(this *SingleAnalogControllerVisitor, javaSelf any, playerInputId int) *SingleAnalogControllerVisitor {
    
    JavaInit_NewAnalogControllerVisitor(&this.AnalogControllerVisitor, javaSelf)
    this.initFields()
        this.PlayerInputId = playerInputId
    return this
}


func (this *SingleAnalogControllerVisitor) Process(allbinaryLayerManager IAllBinaryLayerManager, analogLocationInputProcessor IAnalogLocationInputProcessor) {
allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

analogLocationInputProcessor = JavaDesktopDynamic(analogLocationInputProcessor)

        var analogLocationInput *AnalogLocationInput = AnalogLocationInputFactory_GetInstance().GetInstanceForPlayer(this.PlayerInputId); _ = analogLocationInput
        analogLocationInputProcessor.Process(allbinaryLayerManager, analogLocationInput)
}

