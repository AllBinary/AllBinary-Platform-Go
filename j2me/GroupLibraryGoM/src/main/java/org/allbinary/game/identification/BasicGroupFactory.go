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

type BasicGroupFactory struct {
    NAME string
    NO_SUCH_GROUP string
    GOOD *Group
    ENEMY *Group
    ENEMY_ON_LEVEL *Group
    NONE *Group
    GOOD_ARRAY []*Group
    ENEMY_ARRAY []*Group
    ENEMY_ON_LEVEL_ARRAY []*Group
    NONE_ARRAY []*Group
}

var BasicGroupFactory_Instance any 

func (this *BasicGroupFactory) initFields() {
    this.NAME = "GROUP_NAME"
    this.NO_SUCH_GROUP = "No Such Group: "
    this.GOOD = NewGroup("Good Guys", int16(Java_Int(0)))
    this.ENEMY = NewGroup("Bad Guys", int16(Java_Int(1)))
    this.ENEMY_ON_LEVEL = NewGroup("Bad Guys on Level", int16(Java_Int(2)))
    this.NONE = NewGroup("Not On A Team", int16(Java_Int(3)))
    this.GOOD_ARRAY = []*Group{this.GOOD}
    this.ENEMY_ARRAY = []*Group{this.ENEMY}
    this.ENEMY_ON_LEVEL_ARRAY = []*Group{this.ENEMY, this.ENEMY_ON_LEVEL}
    this.NONE_ARRAY = []*Group{this.NONE}
}

func NewBasicGroupFactory() *BasicGroupFactory {
javaObject := new(BasicGroupFactory)
 return JavaInit_NewBasicGroupFactory(javaObject, javaObject) }
func JavaInit_NewBasicGroupFactory(this *BasicGroupFactory, javaSelf any) *BasicGroupFactory {
BasicGroupFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func BasicGroupFactory_GetInstance() *BasicGroupFactory {
BasicGroupFactory_EnsureInitialized()

        if (*BasicGroupFactory_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*BasicGroupFactory_Instance_Access()) = NewBasicGroupFactory()
        }
        return func() *BasicGroupFactory { value := any((*BasicGroupFactory_Instance_Access())); if value == nil { var zero *BasicGroupFactory; return zero }; return value.(*BasicGroupFactory) }()
}


var BasicGroupFactory_classInit JavaClassInit
func BasicGroupFactory_EnsureInitialized() {
BasicGroupFactory_classInit.Ensure(func() {
BasicGroupFactory_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func BasicGroupFactory_Instance_Access() *any { BasicGroupFactory_EnsureInitialized(); return &BasicGroupFactory_Instance }
