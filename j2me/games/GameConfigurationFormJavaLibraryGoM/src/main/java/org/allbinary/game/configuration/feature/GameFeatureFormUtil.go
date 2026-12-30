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

type GameFeatureFormUtil struct {
    LogUtil *LogUtil
    MeUtil *MIDPUtil
}

var GameFeatureFormUtil_Instance *GameFeatureFormUtil 

func (this *GameFeatureFormUtil) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.MeUtil = MIDPUtil_GetInstance()
}

func NewGameFeatureFormUtil() *GameFeatureFormUtil {
javaObject := new(GameFeatureFormUtil)
 return JavaInit_NewGameFeatureFormUtil(javaObject, javaObject) }
func JavaInit_NewGameFeatureFormUtil(this *GameFeatureFormUtil, javaSelf any) *GameFeatureFormUtil {
GameFeatureFormUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func GameFeatureFormUtil_GetInstance() *GameFeatureFormUtil {
GameFeatureFormUtil_EnsureInitialized()

        return (*GameFeatureFormUtil_Instance_Access())
}


func (this *GameFeatureFormUtil) GetChoiceGroup(hashtable *ABHashtable[any, any], name string, option int) IChoiceGroup {
        var stringMaker *StringMaker = NewStringMaker(); _ = stringMaker
        var choiceGroup IChoiceGroup = NewChoiceGroup(name, option, StringUtil_GetInstance().GetArrayInstance(), (*NullImage_NULL_IMAGE_ARRAY_Access())); _ = choiceGroup
        var list IBasicArrayList = func() IBasicArrayList { value := any(hashtable.Get(func() any { value := any(name); if value == nil { var zero any; return zero }; return value.(any) }())); if value == nil { var zero IBasicArrayList; return zero }; return value.(IBasicArrayList) }(); _ = list
        var features *Features = Features_GetInstance(); _ = features
        var ADD_CHOICE string = ": Adding Choice: "; _ = ADD_CHOICE
        var GET_CHOICE_GROUP string = "getChoiceGroup"; _ = GET_CHOICE_GROUP
        var size int = list.Size(); _ = size
        for index := int(0); index < size; index++ {
            var gameFeature IFeature = func() IFeature { value := any(list.BasicArrayList_().ObjectArray[index]); if value == nil { var zero IFeature; return zero }; return value.(IFeature) }(); _ = gameFeature
            stringMaker.Delete(0, stringMaker.Length())
            this.LogUtil.PutF(JavaDesktopString(stringMaker.Append(name).Append(ADD_CHOICE).Append(JavaDesktopString(gameFeature))), this, GET_CHOICE_GROUP)
            choiceGroup.Append(JavaDesktopString(gameFeature), (*NullImage_NULL_IMAGE_Access()))
            if features.IsFeature(gameFeature) {
                choiceGroup.SetSelectedIndex(index, true)
            }
        }
        return choiceGroup
}


func (this *GameFeatureFormUtil) AddChoiceGroup(form ICommandForm, hashtable *ABHashtable[any, any], option int) {
form = JavaDesktopDynamic(form)

        var stringMaker *StringMaker = NewStringMaker(); _ = stringMaker
        var ADDING_CHOICE_GROUP string = "Adding Choice Group: "; _ = ADDING_CHOICE_GROUP
        var ADD_CHOICE_GROUP string = "addChoiceGroup"; _ = ADD_CHOICE_GROUP
        var size int = hashtable.Size(); _ = size
        var objectArray []any = HashtableUtil_GetInstance().GetKeysAsArray(hashtable); _ = objectArray
        var name string; _ = name
        for index := int(0); index < size; index++ {
            name = func() string { value := any(objectArray[index]); if value == nil { var zero string; return zero }; return value.(string) }()
            stringMaker.Delete(0, stringMaker.Length())
            this.LogUtil.PutF(JavaDesktopString(stringMaker.Append(ADDING_CHOICE_GROUP).Append(name)), this, ADD_CHOICE_GROUP)
            this.MeUtil.AppendItem(form, this.GetChoiceGroup(hashtable, name, option))
        }
}


// throws Exception
func (this *GameFeatureFormUtil) SetDefault(form ICommandForm) {
form = JavaDesktopDynamic(form)

        var size int = form.Size(); _ = size
        for index := int(0); index < size; index++ {
            var item ILcduiItem = form.Get(index); _ = item
            if func() bool { _, ok := any(item).(*GameConfigurationGauge); return ok }() {
                GameConfigurationUtil_GetInstance().SetDefault(func() *GameConfigurationGauge { value := any(item); if value == nil { var zero *GameConfigurationGauge; return zero }; return value.(*GameConfigurationGauge) }())
            } else if func() bool { _, ok := any(item).(IChoiceGroup); return ok }() {
                GameFeatureUtil_GetInstance().SetDefault(func() IChoiceGroup { value := any(item); if value == nil { var zero IChoiceGroup; return zero }; return value.(IChoiceGroup) }())
            }
        }
}

var GameFeatureFormUtil_classInit JavaClassInit
func GameFeatureFormUtil_EnsureInitialized() {
GameFeatureFormUtil_classInit.Ensure(func() {
GameFeatureFormUtil_Instance = NewGameFeatureFormUtil()
})
}
func GameFeatureFormUtil_Instance_Access() **GameFeatureFormUtil { GameFeatureFormUtil_EnsureInitialized(); return &GameFeatureFormUtil_Instance }
