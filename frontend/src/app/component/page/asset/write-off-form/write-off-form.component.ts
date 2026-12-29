import { Component, OnInit } from '@angular/core'
import { CommonModule } from '@angular/common'
import { FormsModule } from '@angular/forms'
import { getApiWithAuth, postApiWithAuth } from '../../../../../tool/httpRequest-auth'
import { NzTableModule } from 'ng-zorro-antd/table'
import { NzButtonModule } from 'ng-zorro-antd/button'
import { NzModalModule, NzModalService } from 'ng-zorro-antd/modal'
import { NzInputModule } from 'ng-zorro-antd/input'
import { NzFormModule } from 'ng-zorro-antd/form'
import moment from 'moment'
import { NzMessageService } from 'ng-zorro-antd/message'
import { NzPaginationModule } from 'ng-zorro-antd/pagination'
import { AssetFormDto } from './interface'
import { NzSelectModule } from 'ng-zorro-antd/select'
import { NzDatePickerModule } from 'ng-zorro-antd/date-picker'
import { NzCheckboxModule } from 'ng-zorro-antd/checkbox'
import { NzInputNumberModule } from 'ng-zorro-antd/input-number'
import { ActivatedRoute, Router } from '@angular/router'
import { Subscription, timer } from 'rxjs'
import { MatButtonModule } from '@angular/material/button'
import { MatIconModule } from '@angular/material/icon'
import { UserStoreService } from '../../../../../state/user.service'
import { findMenuItem } from '../../../tool-function'
import { FilterListApi, ListOption } from '../../../components/filter-list/filter-list.component';

@Component({
    // selector: 'app-footer',
    standalone: true,
    imports: [
        CommonModule,
        NzFormModule,
        NzButtonModule,
        FormsModule,
        NzModalModule,
        NzTableModule,
        NzInputModule,
        NzPaginationModule,
        NzSelectModule,
        NzDatePickerModule,
        NzCheckboxModule,
        NzInputNumberModule,
        MatIconModule,
        MatButtonModule,
        FilterListApi
    ],
    templateUrl: './write-off-form.component.html',
    styleUrl: './write-off-form.component.css',
})
export class WriteOffFormComponent implements OnInit {
    private rightSubscription: Subscription
    private userRightSubscription: Subscription
    constructor(
        private route: ActivatedRoute, 
        private routeTo: Router,
        private message: NzMessageService,
        private userStoreService: UserStoreService
    ) {
        this.rightSubscription = this.userStoreService.menuRole$.subscribe((data: any) => {
            const answer = findMenuItem(data, 'Asset List', 'asset-lists')
            this.userRightInside = {
                read: answer?.read ?? false,
                write: answer?.write ?? false,
                update: answer?.update ?? false,
                delete: answer?.delete ?? false,
                upload: answer?.upload ?? false
                 // keep default value
            }
        })

        this.userRightSubscription = this.userStoreService.user$.subscribe((data: any) => {
            this.superAdmin = data.superAdmin
            if (data.superAdmin !== true) {
                this.placeLists = data.locations
                this.deptLists = data.departments
            }
        })
    }

    ngOnDestroy() {
        if (this.userStoreService.menuRole$) {
            this.rightSubscription.unsubscribe()
        }
        if (this.userStoreService.user$) {
            this.userRightSubscription.unsubscribe()
        }
    }

    superAdmin: boolean = false

    userRightInside: any = {
        read: false,
        write: false,
        update: false,
        delete: false
    }

    editForm: AssetFormDto = {
        _id: '',
        assetCode: '',
        assetName: '',
        unit: '',
        typeId: '',
        deptId: '',
        placeId: '',
        purchaseDate: '',
        description: '',
        sponsor:  false,
        sponsorName: '',
        cost: 0,
        serialNo:  '',
        invoiceNo: '',
        invoiceDate: '',
        invoiceRemark:  '',
        vendorId:  '',
        remark:  '',
        taxInfofId:  '',
        taxCountryCode:  '',
        taxCode:  '',
        taxRate:  0,
        includeTax: false,
        afterBeforeTax: 0,
        accountCode:  '',
        accountName: '',
        brandCode: '',
        brandName: '',
        chequeNo: '',
        maintenancePeriodStart: '',
        maintenancePeriodEnd: '',
        voucherNo: '',
        voucherUsedDate: '',
        assetListFiles: [],
        reason: '',
        lastDay: '',
        disposalMethod: '',
        remainingValue: 0,
        depreciationRate: 0,
        yearNumber: 0
    }

    taxInformation: boolean = false

    theId: any = ''


    ngOnInit() {
        this.route.queryParams.subscribe((x: any) => {
            if (x.id) {
                this.theId = x.id
                this.getOne()
                this.loadCodeTypeList()
                this.loadTypeList()
                this.loadDeptList()
                this.loadLocationList()
                this.loadVendorList() 
            }
        })
        
    }

    dataCal() {
        const typeData = this.typeLists.find((x: any) => x._id === this.editForm.typeId)
        this.editForm.depreciationRate = typeData.depreciationRate * 100
        const today = new Date()
        const oldDate = new Date(this.editForm.purchaseDate)

        const yearGap = today.getFullYear() - oldDate.getFullYear()
        this.editForm.yearNumber = yearGap

        const todayValue = (this.editForm.cost * typeData.depreciationRate) / yearGap
        this.editForm.remainingValue = todayValue
    }

    dateFieldFormat(data: string) {
        return data ? moment(data).format(`yyyy-MM-DDTHH:mm:ss`) : null
    }

    async getOne() {
        const result = await getApiWithAuth(`/asset/asset-list/one/${ this.theId}`)
        this.editForm = result
        this.editForm.invoiceDate = this.dateFieldFormat(result.repairInvoiceDate) || ''
        this.editForm.voucherUsedDate = this.dateFieldFormat(result.voucherUsedDate) || ''
        this.editForm.maintenancePeriodStart = this.dateFieldFormat(result.maintenancePeriodStart) || ''
        this.editForm.maintenancePeriodEnd = this.dateFieldFormat(result.maintenancePeriodEnd) || ''
    }

    typeLists: any[] = []
    async loadTypeList() {
        this.typeLists = await getApiWithAuth('/asset/type/getAll')
        this.dataCal()
    }

    deptLists: any[] = []
    async loadDeptList() {
        if (this.superAdmin === true) {
            this.deptLists = await getApiWithAuth('/sys/department/getAll')
        }
    }

    placeLists: any[] = []
    async loadLocationList() {
        if (this.superAdmin === true) {
            this.placeLists = await getApiWithAuth('/base/location/getAll')
        }
    }

    vendorLists: any[] = []
    async loadVendorList() {
        this.vendorLists = await getApiWithAuth('/base/vendor/getAll')
    }

    typeCodeList: any[] = []
    async loadCodeTypeList() {
        this.typeCodeList = await getApiWithAuth('/base/code-type/get-type/WriteOff')
    }

    backTo() {
        this.routeTo.navigate(['/asset-lists'])
    }

    removeDialog: boolean = false

    async goToWriteOff() {
        const finalForm = {
            assetId: this.editForm._id,
            lastPlaceId: this.editForm.placeId,
            reason: this.editForm.reason,
            lastDay: this.editForm.lastDay,
            disposalMethod: this.editForm.disposalMethod,
            remainingValue: this.editForm.remainingValue
        }

        const res = await postApiWithAuth('/asset/write-off/create', finalForm)
        
        if (res.finish === true) {
            this.message.info(res.message)
            timer(2500).subscribe(() => {
                this.backTo()
            })
        } else {
            this.message.error(res.error)
        }
    }

    closeRemoveDialog() {
        this.removeDialog = false
    }

    showDialog() {
        this.removeDialog = true
    }

    valueOnChange(event: any) {
        const typeData = this.typeLists.find((x: any) => x._id === this.editForm.typeId)
        const oldDate = new Date(this.editForm.purchaseDate)

        const yearGap = event.getFullYear() - oldDate.getFullYear()
        this.editForm.yearNumber = yearGap

        let todayValue = 0
        if (yearGap > 0) {
            todayValue = (this.editForm.cost * typeData.depreciationRate) / yearGap
        } else {
            todayValue = (this.editForm.cost * typeData.depreciationRate)
        }
        this.editForm.remainingValue = todayValue
    }

    backToList() {
        this.routeTo.navigate([`/asset-lists`])
    }
    /* new filter field */
    assetTypeTotal: number = 0
    assetTypes: any = []
    assetTypeOptions: ListOption[] = [];
    assetTypeSearchForm: any = {
        typeCode: '',
        typeName: '',
        page: 1,
        limit: 10
    }
    loadAssetTypeLists = async (
        url: string,
        body: Record<string, unknown>,
     ): Promise<ListOption[]> => {
        const payload = {
          ...this.assetTypeSearchForm,
          ...body,
        }
    
        try {
            const res = await postApiWithAuth(url, payload);
        
            this.assetTypes = res.lists ?? [];
            this.assetTypeTotal = res.total ?? 0;
        
            this.assetTypeOptions = this.assetTypes.map((a: any) => ({
                value: a._id,
                label: `${a.typeCode} - ${a.typeName}`,
            }));
    
          return this.assetTypeOptions;
        } catch (error) {
            this.message.error('API request failed')
            throw error
        }
    }

    // Department data
    deptTotal: number = 0
    depts: any = []
    deptOptions: ListOption[] = [];
    deptSearchForm: any = {
        deptCode: '',
        deptName: '',
        page: 1,
        limit: 10
    }
    loadDeptLists = async (
        url: string,
        body: Record<string, unknown>,
    ): Promise<ListOption[]> => {
        const payload = {
          ...this.deptSearchForm,
          ...body,
        }
    
        try {
            const res = await postApiWithAuth(url, payload)
        
            this.depts = res.lists ?? []
            this.deptTotal = res.total ?? 0
        
            this.deptOptions = this.depts.map((a: any) => ({
                value: a._id,
                label: `${a.deptCode} - ${a.deptName}`,
            }));
        
            return this.deptOptions
        } catch (error) {
            this.message.error('API request failed')
            throw error
        }
    }

    // Location data
    placeTotal: number = 0
    places: any = []
    placeOptions: ListOption[] = [];
    placeSearchForm: any = {
        placeCode: '',
        placeName: '',
        page: 1,
        limit: 10
    }
    loadPlaceLists = async (
        url: string,
        body: Record<string, unknown>,
    ): Promise<ListOption[]> => {
        const payload = {
          ...this.placeSearchForm,
          ...body,
        }
    
        try {
            const res = await postApiWithAuth(url, payload);
        
            this.places = res ?? [];
            this.placeTotal = res.length ?? 0;
        
            this.placeOptions = this.places.map((a: any) => ({
                value: a._id,
                label: `${a.placeCode} - ${a.placeName}`,
            }))
    
            return this.placeOptions
        } catch (error) {
            this.message.error('API request failed')
            throw error
        }
    }

    // Vendor data
    vendorTotal: number = 0
    vendors: any = []
    vendorOptions: ListOption[] = [];
    vendorSearchForm: any = {
        vendorCode: '',
        vendorName: '',
        page: 1,
        limit: 10
    }
    loadVendorLists = async (
        url: string,
        body: Record<string, unknown>,
    ): Promise<ListOption[]> => {
        const payload = {
          ...this.vendorSearchForm,
          ...body,
        }
    
        try {
            const res = await postApiWithAuth(url, payload);
        
            this.vendors = res.lists ?? [];
            this.vendorTotal = res.total ?? 0;
        
            this.vendorOptions = this.vendors.map((a: any) => ({
                value: a._id,
                label: `${a.vendorCode} - ${a.vendorName}`,
            }));
    
            return this.vendorOptions;
        } catch (error) {
            this.message.error('API request failed')
            throw error;
        }
    }
}