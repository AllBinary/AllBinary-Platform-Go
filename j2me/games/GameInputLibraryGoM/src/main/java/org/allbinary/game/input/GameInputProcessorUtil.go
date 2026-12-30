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

type GameInputProcessorUtil struct {
}


func NewGameInputProcessorUtil() *GameInputProcessorUtil {
javaObject := new(GameInputProcessorUtil)
 return JavaInit_NewGameInputProcessorUtil(javaObject, javaObject) }
func JavaInit_NewGameInputProcessorUtil(this *GameInputProcessorUtil, javaSelf any) *GameInputProcessorUtil {
    
    return this
}


func GameInputProcessorUtil_Init(inputProcessorArray []IGameInputProcessor) {
        var noInputProcessor IGameInputProcessor = GameInputProcessor_GetInstance(); _ = noInputProcessor
        var total int = InputFactory_GetInstance().MAX; _ = total
        for index := int(0); index < total; index++ {
            var inputProcessorCanBeNull IGameInputProcessor = inputProcessorArray[index]; _ = inputProcessorCanBeNull
            if inputProcessorCanBeNull == nil {
                inputProcessorArray[index] = noInputProcessor
            }
        }
}

