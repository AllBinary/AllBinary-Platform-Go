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

type ScrollMapDownGameInputProcessor struct {
    ScrollMapGameInputProcessor
}



func NewScrollMapDownGameInputProcessor(scrollMapPlayerGameInput *ScrollMapPlayerGameInput) *ScrollMapDownGameInputProcessor {
javaObject := new(ScrollMapDownGameInputProcessor)
 return JavaInit_NewScrollMapDownGameInputProcessor(javaObject, javaObject, scrollMapPlayerGameInput) }
func JavaInit_NewScrollMapDownGameInputProcessor(this *ScrollMapDownGameInputProcessor, javaSelf any, scrollMapPlayerGameInput *ScrollMapPlayerGameInput) *ScrollMapDownGameInputProcessor {
    
        JavaInit_NewScrollMapGameInputProcessor(&this.ScrollMapGameInputProcessor, javaSelf, scrollMapPlayerGameInput)
    return this
}


// throws Exception
func (this *ScrollMapDownGameInputProcessor) ProcessEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent) {
allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

        this.ScrollMapPlayerGameInput.Down()
}
