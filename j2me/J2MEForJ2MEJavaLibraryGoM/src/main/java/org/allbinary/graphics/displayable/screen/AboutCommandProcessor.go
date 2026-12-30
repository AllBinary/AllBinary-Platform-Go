/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2022 AllBinary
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

type AboutCommandProcessor struct {
}

var AboutCommandProcessor_Instance *AboutCommandProcessor 

func NewAboutCommandProcessor() *AboutCommandProcessor {
javaObject := new(AboutCommandProcessor)
 return JavaInit_NewAboutCommandProcessor(javaObject, javaObject) }
func JavaInit_NewAboutCommandProcessor(this *AboutCommandProcessor, javaSelf any) *AboutCommandProcessor {
AboutCommandProcessor_EnsureInitialized()

    
    return this
}


func AboutCommandProcessor_GetInstance() *AboutCommandProcessor {
AboutCommandProcessor_EnsureInitialized()

        return (*AboutCommandProcessor_Instance_Access())
}


func (this *AboutCommandProcessor) Process(midletCommandListener CommandListener, command ICommand, canvas ICanvas) {
midletCommandListener = JavaDesktopDynamic(midletCommandListener)

command = JavaDesktopDynamic(command)

canvas = JavaDesktopDynamic(canvas)

        midletCommandListener.CommandAction(command, canvas)
}


var AboutCommandProcessor_classInit JavaClassInit
func AboutCommandProcessor_EnsureInitialized() {
AboutCommandProcessor_classInit.Ensure(func() {
AboutCommandProcessor_Instance = NewAboutCommandProcessor()
})
}
func AboutCommandProcessor_Instance_Access() **AboutCommandProcessor { AboutCommandProcessor_EnsureInitialized(); return &AboutCommandProcessor_Instance }
