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

type GameConfigurationTextInput struct {
    Label string
    Text string
}

var GameConfigurationTextInput_Hashtable *ABHashtable[any, any] 
var GameConfigurationTextInput_SIMULATOR_IP *GameConfigurationTextInput 
var GameConfigurationTextInput_SIMULATOR_PORT *GameConfigurationTextInput 

func (this *GameConfigurationTextInput) initFields() {
    this.Label = StringUtil_GetInstance().EMPTY_STRING
    this.Text = StringUtil_GetInstance().EMPTY_STRING
}


func NewGameConfigurationTextInput(label string, text string) *GameConfigurationTextInput {
javaObject := new(GameConfigurationTextInput)
 return JavaInit_NewGameConfigurationTextInput(javaObject, javaObject, label, text) }
func JavaInit_NewGameConfigurationTextInput(this *GameConfigurationTextInput, javaSelf any, label string, text string) *GameConfigurationTextInput {
GameConfigurationTextInput_EnsureInitialized()

    
    this.initFields()
        this.SetText(text)
        this.SetLabel(label)
        (*GameConfigurationTextInput_Hashtable_Access()).Put(this.GetLabel(), this)
    return this
}


func GameConfigurationTextInput_Update(textField ITextField) {
textField = JavaDesktopDynamic(textField)

GameConfigurationTextInput_EnsureInitialized()

        var anyType any = func() any { value := any(textField.GetLabel()); if value == nil { var zero any; return zero }; return value.(any) }(); _ = anyType
        var gameConfigurationTextInput *GameConfigurationTextInput = func() *GameConfigurationTextInput { value := any((*GameConfigurationTextInput_Hashtable_Access()).Get(anyType)); if value == nil { var zero *GameConfigurationTextInput; return zero }; return value.(*GameConfigurationTextInput) }(); _ = gameConfigurationTextInput
        gameConfigurationTextInput.SetText(textField.GetString())
}


func (this *GameConfigurationTextInput) SetText(text string) {
        this.Text = text
}


func (this *GameConfigurationTextInput) GetText() string {
        return this.Text
}


func (this *GameConfigurationTextInput) SetLabel(label string) {
        this.Label = label
}


func (this *GameConfigurationTextInput) GetLabel() string {
        return this.Label
}


func GameConfigurationTextInput_GetHashtable() *ABHashtable[any, any] {
GameConfigurationTextInput_EnsureInitialized()

        return (*GameConfigurationTextInput_Hashtable_Access())
}


var GameConfigurationTextInput_classInit JavaClassInit
func GameConfigurationTextInput_EnsureInitialized() {
GameConfigurationTextInput_classInit.Ensure(func() {
GameConfigurationTextInput_Hashtable = StdUtil_GetInstance().CreateHashtable()
GameConfigurationTextInput_SIMULATOR_IP = NewGameConfigurationTextInput("IP: ", "192.168.1.3")
GameConfigurationTextInput_SIMULATOR_PORT = NewGameConfigurationTextInput("Port: ", "8010")
})
}
func GameConfigurationTextInput_Hashtable_Access() **ABHashtable[any, any] { GameConfigurationTextInput_EnsureInitialized(); return &GameConfigurationTextInput_Hashtable }
func GameConfigurationTextInput_SIMULATOR_IP_Access() **GameConfigurationTextInput { GameConfigurationTextInput_EnsureInitialized(); return &GameConfigurationTextInput_SIMULATOR_IP }
func GameConfigurationTextInput_SIMULATOR_PORT_Access() **GameConfigurationTextInput { GameConfigurationTextInput_EnsureInitialized(); return &GameConfigurationTextInput_SIMULATOR_PORT }
