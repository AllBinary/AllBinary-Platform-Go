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

type BasicGroupItemsEntity struct {
    AbSqlBean
    LogUtil *LogUtil
    BasicItemData *BasicItemData
    TableName string
}

// Implements BasicGroupItemsEntityInterface


func (this *BasicGroupItemsEntity) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.BasicItemData = BasicItemData_GetInstance()
    this.TableName = "basicgroupeditems"
}


func NewBasicGroupItemsEntity() *BasicGroupItemsEntity {
    this := &BasicGroupItemsEntity{}
        this.AbSqlBean = *NewAbSqlBean(NewInventoryDbInitInfo())
        this.initFields()
        this.SetTableName(this.TableName)
    return this
}


func (this *BasicGroupItemsEntity) Insert(values IBasicArrayList) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, this.INSERT, e)
            }
                }
            }()
            this.AbSqlBean.Insert(values)
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.PutF(this.CommonStrings.SUCCESS, this, this.INSERT)
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *BasicGroupItemsEntity) Delete(value string) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, this.CommonStrings.Delete, e)
            }
                }
            }()
            this.AbSqlBean.DeleteWhere(this.BasicItemData.ID, value)
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.PutF(this.CommonStrings.SUCCESS, this, this.CommonStrings.Delete)
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *BasicGroupItemsEntity) CreateTableStatement() string {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append(this.SqlStrings.CREATE_TABLE).Append(this.TableName).Append(this.SqlStrings.START).Append(this.BasicItemData.ID).Append(this.SqlTypeStrings.MAX_BIG_INT_UNSIGNED_NOT_NULL).Append(BasicGroupItemData_ITEM_ONE).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(BasicGroupItemData_ITEM_TWO).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(BasicGroupItemData_ITEM_THREE).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(BasicGroupItemData_ITEM_FOUR).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(BasicGroupItemData_ITEM_FIVE).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(BasicGroupItemData_ITEM_SIX).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(BasicGroupItemData_ITEM_SEVEN).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(BasicGroupItemData_ITEM_EIGHT).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(BasicGroupItemData_ITEM_NINE).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(BasicGroupItemData_ITEM_TEN).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(EntryData_GetInstance().TIMECREATED).Append(this.SqlTypeStrings.MAX_BIG_INT_UNSIGNED_NOT_NULL).Append(EntryData_GetInstance().LASTMODIFIED).Append(this.SqlTypeStrings.MAX_BIG_INT_UNSIGNED_NOT_NULL).Append(this.SqlStrings.PRIMARY_KEY).Append(this.BasicItemData.ID).Append(this.SqlStrings.END)
        return fmt.Sprint(stringBuffer)
}


func (this *BasicGroupItemsEntity) CreateTable_Java() string {
        return this.AbSqlBean.CreateTable(this.CreateTableStatement())
}


func (this *BasicGroupItemsEntity) Update(updatedValues *HashMap) {
        this.AbSqlBean.UpdateWhere(this.BasicItemData.ID, func() string { value := any(updatedValues.Get(this.BasicItemData.ID)); if value == nil { var zero string; return zero }; return value.(string) }(), updatedValues)
}


func (this *BasicGroupItemsEntity) DropTable() string {
        return this.AbSqlBean.DropTable()
}

