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

type StreetAddressesEntity struct {
    AbSqlBean
    LogUtil *LogUtil
    UserName string
}

// Implements StreetAddressesEntityInterface

// The Java class StreetAddressesEntity has subclasses so its variables are this interface
type IStreetAddressesEntity interface {
    IAbSqlBean
    StreetAddressesEntity_() *StreetAddressesEntity
    Remove(index int)
    Add(args ...any)
    Update(address *StreetAddress)
    GetLastId() string
    Get(args ...any) any
    GetDefault() *StreetAddress
    SetDefault(value string)
    GetUserName() string
    CreateTableStatement() string
    CreateTable_Java() string
    Drop() string
    DropTable() string
}

func (this *StreetAddressesEntity) StreetAddressesEntity_() *StreetAddressesEntity {
    return this
}


func (this *StreetAddressesEntity) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
}




// Java overloads of new StreetAddressesEntity
func NewStreetAddressesEntity(args ...any) *StreetAddressesEntity {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 0 {
            return NewStreetAddressesEntity_1()
        }
        if len(args) == 1 && Java_IsArg[string](args[0], pass) {
            return NewStreetAddressesEntity_2(Java_Arg[string](args[0]))
        }
    }
    panic("No Java overload of new StreetAddressesEntity for the arguments")
}
func NewStreetAddressesEntity_1() *StreetAddressesEntity {
    this := &StreetAddressesEntity{}
        this.AbSqlBean = *NewAbSqlBean(NewUserDbInitInfo())
        this.initFields()
    return this
}


func NewStreetAddressesEntity_2(userName string) *StreetAddressesEntity {
    this := &StreetAddressesEntity{}
        this.AbSqlBean = *NewAbSqlBean(NewUserDbInitInfo())
        this.initFields()
        this.UserName = userName
    return this
}


func (this *StreetAddressesEntity) Remove(index int) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, "remove", e)
            }
                }
            }()
            var whereHashMap *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = whereHashMap
            whereHashMap.Put(UserData_USERNAME, this.UserName)
            whereHashMap.Put(StreetAddressData_ID, func() string { value := any(fmt.Sprint(index)); if value == nil { var zero string; return zero }; return value.(string) }())
            this.AbSqlBean.DeleteWhere(whereHashMap)
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.PutF(this.CommonStrings.SUCCESS, this, "remove")
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *StreetAddressesEntity) Add_1(address *StreetAddress) {
        this.Add(address, TableDataFactory_GetInstance().INTEGER_MAX_VALUE_STRING)
}

// Java overloads of StreetAddressesEntity.add
func (this *StreetAddressesEntity) Add(args ...any) {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 1 && Java_IsArg[*StreetAddress](args[0], pass) {
            this.Add_1(Java_Arg[*StreetAddress](args[0]))
            return
        }
        if len(args) == 2 && Java_IsArg[*StreetAddress](args[0], pass) && Java_IsArg[string](args[1], pass) {
            this.Add_2(Java_Arg[*StreetAddress](args[0]), Java_Arg[string](args[1]))
            return
        }
    }
    panic("No Java overload of StreetAddressesEntity.add for the arguments")
}


func (this *StreetAddressesEntity) Add_2(address *StreetAddress, index string) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, "add", e)
            }
                }
            }()
            var values IBasicArrayList = NewBasicArrayListD(); _ = values
            values.Add(index)
            values.Add(this.UserName)
            values.Add(StringUtil_GetInstance().EMPTY_STRING)
            values.Add(address.GetName())
            values.Add(address.GetStreet())
            values.Add(address.GetCity())
            values.Add(address.GetState())
            values.Add(address.GetCode())
            values.Add(address.GetCountry())
            var calendar *Calendar = Calendar_GetInstance(); _ = calendar
            var time string = fmt.Sprint(int64(calendar.GetTimeInMillis())); _ = time
            values.Add(time)
            this.AbSqlBean.Insert(values)
            this.SetDefault(this.GetLastId())
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.PutF(this.CommonStrings.SUCCESS, this, "add")
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *StreetAddressesEntity) Update(address *StreetAddress) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, "add", e)
            }
                }
            }()
            var addressHashMap *HashMap = address.ToHashMap(); _ = addressHashMap
            var whereKeyValuePairs *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = whereKeyValuePairs
            whereKeyValuePairs.Put(StreetAddressData_ID, address.GetId())
            whereKeyValuePairs.Put(UserData_USERNAME, this.UserName)
            this.AbSqlBean.UpdateWhere(whereKeyValuePairs, addressHashMap)
            this.SetDefault(address.GetId())
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.PutF(this.CommonStrings.SUCCESS, this, "update")
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *StreetAddressesEntity) GetLastId() string {
        return this.AbSqlBean.GetLargestIntegerInColumnWhere(StreetAddressData_ID, UserData_USERNAME, this.UserName)
}


func (this *StreetAddressesEntity) Get_1() IBasicArrayList {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 IBasicArrayList) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, this.CommonStrings.GET, e)
            }
            tryControl1, tryResult1 = 1, nil; return
                }
            }()
            var streetAddressVector IBasicArrayList = NewBasicArrayListD(); _ = streetAddressVector
            var keyAndValue *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = keyAndValue
            keyAndValue.Put(UserData_USERNAME, this.UserName)
            var addressList IBasicArrayList = this.AbSqlBean.GetRows(keyAndValue); _ = addressList
            var size int = addressList.Size(); _ = size
            for index := int(0); index < size; index++ {
                var addressHashMap *HashMap = func() *HashMap { value := any(addressList.Get(index)); if value == nil { var zero *HashMap; return zero }; return value.(*HashMap) }(); _ = addressHashMap
                var streetAddress *StreetAddress = NewStreetAddress(addressHashMap); _ = streetAddress
                if streetAddress != nil {
                    streetAddressVector.Add(streetAddress)
                }
            }
            tryControl1, tryResult1 = 1, streetAddressVector; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}

// Java overloads of StreetAddressesEntity.get
func (this *StreetAddressesEntity) Get(args ...any) any {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 0 {
            return this.Get_1()
        }
        if len(args) == 1 && Java_IsArg[int](args[0], pass) {
            return this.Get_2(Java_Arg[int](args[0]))
        }
    }
    panic("No Java overload of StreetAddressesEntity.get for the arguments")
}


func (this *StreetAddressesEntity) Get_2(index int) *StreetAddress {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 *StreetAddress) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, this.CommonStrings.GET, e)
            }
            tryControl1, tryResult1 = 1, nil; return
                }
            }()
            var keyAndValue *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = keyAndValue
            keyAndValue.Put(UserData_USERNAME, this.UserName)
            keyAndValue.Put(StreetAddressData_ID, fmt.Sprint(index))
            var addressHashMap *HashMap = this.AbSqlBean.GetRow(keyAndValue); _ = addressHashMap
            if addressHashMap != nil {
                tryControl1, tryResult1 = 1, NewStreetAddress(addressHashMap); return
            } else {
                tryControl1, tryResult1 = 1, nil; return
            }
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


func (this *StreetAddressesEntity) GetDefault() *StreetAddress {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 *StreetAddress) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, "getDefault", e)
            }
            tryControl1, tryResult1 = 1, nil; return
                }
            }()
            var addressHashMap *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = addressHashMap
            var updateKeyAndValue *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = updateKeyAndValue
            updateKeyAndValue.Put(StreetAddressData_DEFAULT, StreetAddressData_DEFAULT)
            updateKeyAndValue.Put(UserData_USERNAME, this.UserName)
            addressHashMap = this.AbSqlBean.GetRow(updateKeyAndValue)
            if addressHashMap != nil {
                var streetAddress *StreetAddress = NewStreetAddress(addressHashMap); _ = streetAddress
                if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                    this.LogUtil.PutF(this.CommonStrings.SUCCESS, this, "getDefault")
                }
                tryControl1, tryResult1 = 1, streetAddress; return
            } else {
                if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                    this.LogUtil.PutF("No Default Address Found", this, "getDefault")
                }
                tryControl1, tryResult1 = 1, nil; return
            }
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


func (this *StreetAddressesEntity) SetDefault(value string) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, "setShippingAddress", e)
            }
                }
            }()
            var updateKeyAndValue *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = updateKeyAndValue
            var whereKeyAndValue *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = whereKeyAndValue
            whereKeyAndValue.Put(UserData_USERNAME, this.UserName)
            var streetAddress *StreetAddress = this.GetDefault(); _ = streetAddress
            if streetAddress != nil {
                updateKeyAndValue.Put(StreetAddressData_DEFAULT, StringUtil_GetInstance().EMPTY_STRING)
                whereKeyAndValue.Put(StreetAddressData_ID, streetAddress.GetId())
                this.AbSqlBean.UpdateWhere(whereKeyAndValue, updateKeyAndValue)
            }
            whereKeyAndValue.Put(StreetAddressData_ID, value)
            updateKeyAndValue.Put(StreetAddressData_DEFAULT, StreetAddressData_DEFAULT)
            this.AbSqlBean.UpdateWhere(whereKeyAndValue, updateKeyAndValue)
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLLOGGING) {
                this.LogUtil.PutF(this.CommonStrings.SUCCESS, this, "setDefault")
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *StreetAddressesEntity) GetUserName() string {
        return this.UserName
}


func (this *StreetAddressesEntity) CreateTableStatement() string {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append(this.SqlStrings.CREATE_TABLE).Append(this.GetTableName()).Append(this.SqlStrings.START).Append(StreetAddressData_ID).Append(this.SqlTypeStrings.MAX_BIG_INT_UNSIGNED_AUTO_INCREMENT_NOT_NULL).Append(UserData_USERNAME).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(StreetAddressData_DEFAULT).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(StreetAddressData_NAME).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN_NOT_NULL).Append(StreetAddressData_STREET).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN).Append(StreetAddressData_CITY).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN).Append(StreetAddressData_STATE).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN).Append(StreetAddressData_CODE).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN).Append(StreetAddressData_COUNTRY).Append(this.SqlTypeStrings.MAX_CHAR_COLUMN).Append(EntryData_GetInstance().TIMECREATED).Append(this.SqlTypeStrings.MAX_BIG_INT_UNSIGNED_NOT_NULL).Append(this.SqlStrings.PRIMARY_KEY).Append(StreetAddressData_ID).Append(this.SqlStrings.END)
        return fmt.Sprint(stringBuffer)
}


func (this *StreetAddressesEntity) CreateTable_Java() string {
        return this.AbSqlBean.CreateTable(this.CreateTableStatement())
}


func (this *StreetAddressesEntity) Drop() string {
        return this.AbSqlBean.DropTable()
}


func (this *StreetAddressesEntity) DropTable() string {
        return this.AbSqlBean.DropTable()
}

