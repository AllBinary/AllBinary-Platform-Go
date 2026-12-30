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

type ScreenRepaintProcessor struct {
    Processor
    Displayable IDisplayable
}


func (this *ScreenRepaintProcessor) initFields() {
    
}


func NewScreenRepaintProcessor(displayable IDisplayable) *ScreenRepaintProcessor {
displayable = JavaDesktopDynamic(displayable)

javaObject := new(ScreenRepaintProcessor)
 return JavaInit_NewScreenRepaintProcessor(javaObject, javaObject, displayable) }
func JavaInit_NewScreenRepaintProcessor(this *ScreenRepaintProcessor, javaSelf any, displayable IDisplayable) *ScreenRepaintProcessor {
displayable = JavaDesktopDynamic(displayable)

    
    JavaInit_NewProcessor(&this.Processor, javaSelf)
    this.initFields()
        this.Displayable = displayable
    return this
}


// throws Exception
func (this *ScreenRepaintProcessor) Process() {
        ScreenRepaintUtil_Repaint(this.Displayable)
}

