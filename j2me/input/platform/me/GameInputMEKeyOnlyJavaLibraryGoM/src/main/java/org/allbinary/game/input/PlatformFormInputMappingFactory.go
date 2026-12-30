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

type PlatformFormInputMappingFactory struct {
    LogUtil *LogUtil
    InputToGameKeyMapping *InputToGameKeyMapping
}

var PlatformFormInputMappingFactory_Instance any 

func (this *PlatformFormInputMappingFactory) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.InputToGameKeyMapping = InputToGameKeyMapping_GetNullInstance()
}

func NewPlatformFormInputMappingFactory() *PlatformFormInputMappingFactory {
javaObject := new(PlatformFormInputMappingFactory)
 return JavaInit_NewPlatformFormInputMappingFactory(javaObject, javaObject) }
func JavaInit_NewPlatformFormInputMappingFactory(this *PlatformFormInputMappingFactory, javaSelf any) *PlatformFormInputMappingFactory {
PlatformFormInputMappingFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func PlatformFormInputMappingFactory_GetInstance() *PlatformFormInputMappingFactory {
PlatformFormInputMappingFactory_EnsureInitialized()

        if (*PlatformFormInputMappingFactory_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*PlatformFormInputMappingFactory_Instance_Access()) = NewPlatformFormInputMappingFactory()
        }
        return func() *PlatformFormInputMappingFactory { value := any((*PlatformFormInputMappingFactory_Instance_Access())); if value == nil { var zero *PlatformFormInputMappingFactory; return zero }; return value.(*PlatformFormInputMappingFactory) }()
}


func (this *PlatformFormInputMappingFactory) GetOrCreate() *InputToGameKeyMapping {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 *InputToGameKeyMapping) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            this.LogUtil.Put(commonStrings.EXCEPTION, this, commonStrings.GET_INSTANCE, e)
                }
            }()
            if this.InputToGameKeyMapping == InputToGameKeyMapping_GetNullInstance() {
                var inputToGameKeyMapping *InputToGameKeyMapping = NewInputToGameKeyMapping(); _ = inputToGameKeyMapping
                var gameKeyFactory *GameKeyFactory = GameKeyFactory_GetInstance(); _ = gameKeyFactory
                inputToGameKeyMapping.Add(gameKeyFactory.UP, gameKeyFactory.UP)
                inputToGameKeyMapping.Add(gameKeyFactory.DOWN, gameKeyFactory.DOWN)
                inputToGameKeyMapping.Add(gameKeyFactory.LEFT, gameKeyFactory.LEFT)
                inputToGameKeyMapping.Add(gameKeyFactory.RIGHT, gameKeyFactory.RIGHT)
                inputToGameKeyMapping.Add(gameKeyFactory.KEY_NUM1, gameKeyFactory.GAME_A)
                this.InputToGameKeyMapping = inputToGameKeyMapping
            }
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        return this.InputToGameKeyMapping
}


var PlatformFormInputMappingFactory_classInit JavaClassInit
func PlatformFormInputMappingFactory_EnsureInitialized() {
PlatformFormInputMappingFactory_classInit.Ensure(func() {
PlatformFormInputMappingFactory_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func PlatformFormInputMappingFactory_Instance_Access() *any { PlatformFormInputMappingFactory_EnsureInitialized(); return &PlatformFormInputMappingFactory_Instance }
