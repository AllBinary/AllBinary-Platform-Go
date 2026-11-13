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

type WorkFlowEntity struct {
    AbSqlBean
    LogUtil *LogUtil
    AbeClientInformation AbeClientInformationInterface
    TableName string
    METHOD_GET string
    METHOD_UPDATE string
}

// Implements WorkFlowEntityInterface


func (this *WorkFlowEntity) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.AbeClientInformation = ServiceClientInformationInterfaceFactory_GetInstance()
    this.TableName = "workflows"
    this.METHOD_GET = "get()"
    this.METHOD_UPDATE = "update"
}


func NewWorkFlowEntity() *WorkFlowEntity {
    this := &WorkFlowEntity{}
        this.AbSqlBean = *NewAbSqlBean(NewUserDbInitInfo())
        this.initFields()
        this.SetTableName(this.TableName)
    return this
}


func (this *WorkFlowEntity) Insert(values IBasicArrayList) {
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


func (this *WorkFlowEntity) Delete(name string, storeName string) {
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
            var keysAndValues *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = keysAndValues
            keysAndValues.Put(WorkFlowData_GetInstance().NAME, name)
            keysAndValues.Put(StoreFrontData_GetInstance().NAME, storeName)
            this.AbSqlBean.DeleteWhere(keysAndValues)
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.PutF(this.CommonStrings.SUCCESS, this, this.CommonStrings.Delete)
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}


// throws Exception, LicensingException
func (this *WorkFlowEntity) Get_1(name string, storeName string) WorkFlowInterface {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 WorkFlowInterface) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, this.METHOD_GET, e)
            }
            panic(e)
                }
            }()
            var keysAndValues *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = keysAndValues
            keysAndValues.Put(WorkFlowData_GetInstance().NAME, name)
            keysAndValues.Put(StoreFrontData_GetInstance().NAME, storeName)
            var hashMap *HashMap = this.AbSqlBean.GetRow(keysAndValues); _ = hashMap
            tryControl1, tryResult1 = 1, func() WorkFlowInterface { value := any(DbWorkFlowFactory_GetInstance().GetInstance(this.AbeClientInformation, hashMap)); if value == nil { var zero WorkFlowInterface; return zero }; return value.(WorkFlowInterface) }(); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}

// Java overloads of WorkFlowEntity.get
func (this *WorkFlowEntity) Get(args ...any) any {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 2 && Java_IsArg[string](args[0], pass) && Java_IsArg[string](args[1], pass) {
            return this.Get_1(Java_Arg[string](args[0]), Java_Arg[string](args[1]))
        }
        if len(args) == 1 && Java_IsArg[string](args[0], pass) {
            return this.Get_2(Java_Arg[string](args[0]))
        }
    }
    panic("No Java overload of WorkFlowEntity.get for the arguments")
}


func (this *WorkFlowEntity) Get_2(storeName string) IBasicArrayList {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 IBasicArrayList) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, this.METHOD_GET, e)
            }
            tryControl1, tryResult1 = 1, nil; return
                }
            }()
            var workFlowsVector IBasicArrayList = NewBasicArrayListD(); _ = workFlowsVector
            var keysAndValues *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = keysAndValues
            keysAndValues.Put(StoreFrontData_GetInstance().NAME, storeName)
            var hashMapVector IBasicArrayList = this.AbSqlBean.GetRows(keysAndValues); _ = hashMapVector
            var size int = hashMapVector.Size(); _ = size
            for i := int(0); i < size; i++ {
                var workFlowHashMap *HashMap = func() *HashMap { value := any(hashMapVector.Get(i)); if value == nil { var zero *HashMap; return zero }; return value.(*HashMap) }(); _ = workFlowHashMap
                if workFlowHashMap != nil {
                    workFlowsVector.Add(DbWorkFlowFactory_GetInstance().GetInstance(this.AbeClientInformation, workFlowHashMap))
                }
            }
            tryControl1, tryResult1 = 1, workFlowsVector; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


func (this *WorkFlowEntity) Update(updatedValues *HashMap) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, this.METHOD_UPDATE, e)
            }
                }
            }()
            var wherekeysAndValues *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = wherekeysAndValues
            wherekeysAndValues.Put(WorkFlowData_GetInstance().NAME, func() string { value := any(updatedValues.Get(WorkFlowData_GetInstance().NAME)); if value == nil { var zero string; return zero }; return value.(string) }())
            wherekeysAndValues.Put(StoreFrontData_GetInstance().NAME, func() string { value := any(updatedValues.Get(StoreFrontData_GetInstance().NAME)); if value == nil { var zero string; return zero }; return value.(string) }())
            this.AbSqlBean.UpdateWhere(wherekeysAndValues, updatedValues)
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *WorkFlowEntity) CreateTableStatement() string {
        var workFlowData *WorkFlowData = WorkFlowData_GetInstance(); _ = workFlowData
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append(this.SqlStrings.CREATE_TABLE).Append(this.TableName).Append(this.SqlStrings.START).Append(workFlowData.NAME).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(StoreFrontData_GetInstance().NAME).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(DynamicObjectData_NAME).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(workFlowData.DATA).Append(this.SqlTypeStrings.BLOB_NOT_NULL).Append(EntryData_GetInstance().TIMECREATED).Append(this.SqlTypeStrings.MAX_BIG_INT_UNSIGNED_NOT_NULL).Append(EntryData_GetInstance().LASTMODIFIED).Append(this.SqlTypeStrings.MAX_BIG_INT_UNSIGNED_NOT_NULL).Append(this.SqlStrings.PRIMARY_KEY).Append(workFlowData.NAME).Append(this.SqlStrings.END)
        return fmt.Sprint(stringBuffer)
}


func (this *WorkFlowEntity) CreateTable_Java() string {
        return this.AbSqlBean.CreateTable(this.CreateTableStatement())
}


func (this *WorkFlowEntity) DropTable() string {
        return this.AbSqlBean.DropTable()
}

