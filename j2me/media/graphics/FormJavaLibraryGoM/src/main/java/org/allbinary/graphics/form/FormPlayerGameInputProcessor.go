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

type FormPlayerGameInputProcessor struct {
    Processor
    PlayerGameInputCompositeInterface PlayerGameInputCompositeInterface
}


func (this *FormPlayerGameInputProcessor) initFields() {
    
}


func NewFormPlayerGameInputProcessor(playerGameInputCompositeInterface PlayerGameInputCompositeInterface) *FormPlayerGameInputProcessor {
playerGameInputCompositeInterface = JavaDesktopDynamic(playerGameInputCompositeInterface)

javaObject := new(FormPlayerGameInputProcessor)
 return JavaInit_NewFormPlayerGameInputProcessor(javaObject, javaObject, playerGameInputCompositeInterface) }
func JavaInit_NewFormPlayerGameInputProcessor(this *FormPlayerGameInputProcessor, javaSelf any, playerGameInputCompositeInterface PlayerGameInputCompositeInterface) *FormPlayerGameInputProcessor {
playerGameInputCompositeInterface = JavaDesktopDynamic(playerGameInputCompositeInterface)

    
    JavaInit_NewProcessor(&this.Processor, javaSelf)
    this.initFields()
        this.PlayerGameInputCompositeInterface = playerGameInputCompositeInterface
    return this
}


// throws Exception
func (this *FormPlayerGameInputProcessor) Process() {
        this.PlayerGameInputCompositeInterface.GetPlayerGameInput().Update()
}

