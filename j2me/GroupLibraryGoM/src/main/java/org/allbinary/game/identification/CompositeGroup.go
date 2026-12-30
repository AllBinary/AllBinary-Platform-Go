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

type CompositeGroup struct {
    LogUtil *LogUtil
    GroupInterface *Group
    List IBasicArrayList
}


func (this *CompositeGroup) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
    this.List = NewBasicArrayListD()
}


func NewCompositeGroup(groupInterface *Group) *CompositeGroup {
javaObject := new(CompositeGroup)
 return JavaInit_NewCompositeGroup(javaObject, javaObject, groupInterface) }
func JavaInit_NewCompositeGroup(this *CompositeGroup, javaSelf any, groupInterface *Group) *CompositeGroup {
    
    this.initFields()
        this.GroupInterface = groupInterface
    return this
}


func (this *CompositeGroup) Clear() {
        this.List.Clear()
}


func (this *CompositeGroup) Add(groupInterface *Group) {
        var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
        var groupCommonFactory *GroupCommonFactory = GroupCommonFactory_GetInstance(); _ = groupCommonFactory
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append(groupCommonFactory.ADDING_LABEL)
        stringBuffer.Append(JavaDesktopString(groupInterface))
        stringBuffer.Append(groupCommonFactory.TO_LABEL)
        stringBuffer.Append(StringUtil_GetInstance().ToString(this.GroupInterface))
        this.LogUtil.PutF(JavaDesktopString(stringBuffer), this, commonStrings.ADD)
        this.List.Add(groupInterface)
}


func (this *CompositeGroup) IsInGroup(groupInterface *Group) bool {
        if this.List.Contains(groupInterface) {
            return true
        } else {
            return false
        }
    panic("unreachable")
}


func (this *CompositeGroup) GetGroup() *Group {
        return this.GroupInterface
}

