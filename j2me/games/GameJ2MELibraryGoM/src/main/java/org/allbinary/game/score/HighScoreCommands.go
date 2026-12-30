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

type HighScoreCommands struct {
    DISPLAY ICommand
    PERSONAL ICommand
    WORLD ICommand
}

var HighScoreCommands_Instance *HighScoreCommands 

func (this *HighScoreCommands) initFields() {
    this.DISPLAY = NewCommand("Scores", StringUtil_GetInstance().EMPTY_STRING, Command_SCREEN, 1)
    this.PERSONAL = NewCommand("Personal", StringUtil_GetInstance().EMPTY_STRING, Command_SCREEN, 1)
    this.WORLD = NewCommand("World", StringUtil_GetInstance().EMPTY_STRING, Command_SCREEN, 1)
}

func NewHighScoreCommands() *HighScoreCommands {
javaObject := new(HighScoreCommands)
 return JavaInit_NewHighScoreCommands(javaObject, javaObject) }
func JavaInit_NewHighScoreCommands(this *HighScoreCommands, javaSelf any) *HighScoreCommands {
HighScoreCommands_EnsureInitialized()

    
    this.initFields()
    return this
}


func HighScoreCommands_GetInstance() *HighScoreCommands {
HighScoreCommands_EnsureInitialized()

        return (*HighScoreCommands_Instance_Access())
}

var HighScoreCommands_classInit JavaClassInit
func HighScoreCommands_EnsureInitialized() {
HighScoreCommands_classInit.Ensure(func() {
HighScoreCommands_Instance = NewHighScoreCommands()
})
}
func HighScoreCommands_Instance_Access() **HighScoreCommands { HighScoreCommands_EnsureInitialized(); return &HighScoreCommands_Instance }
