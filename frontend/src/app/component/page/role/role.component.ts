import { Component, OnInit, ViewChild, AfterViewInit } from '@angular/core'
import { CommonModule } from '@angular/common'
import { RouterLink, RouterLinkActive, RouterOutlet, Router } from '@angular/router'
import { FormsModule } from '@angular/forms'
import { deleteApiWithAuth, getApiWithAuth, postApiWithAuth } from '../../../../tool/httpRequest-auth'
import { NzTableModule } from 'ng-zorro-antd/table'
import { NzButtonModule } from 'ng-zorro-antd/button'
import { NzModalModule, NzModalService } from 'ng-zorro-antd/modal'
import { NzInputModule } from 'ng-zorro-antd/input'
import { NzFormModule } from 'ng-zorro-antd/form'
import moment from 'moment'
import { RoleForm } from './interface'
import { NzMessageService } from 'ng-zorro-antd/message'
import { NzPaginationModule } from 'ng-zorro-antd/pagination'
import { NzCheckboxModule } from 'ng-zorro-antd/checkbox'
import { buildTreeForUI } from './function'
import { NzFormatEmitEvent, NzTreeComponent, NzTreeModule, NzTreeNodeOptions } from 'ng-zorro-antd/tree';
import { UserStoreService } from '../../../../state/user.service'
import { read, write } from 'fs'
import { update } from 'plotly.js-dist-min'
import { findMenuItem } from '../../tool-function'
import { Subscription } from 'rxjs'

@Component({
    // selector: 'app-footer',
    standalone: true,
    imports: [
        NzTreeModule, 
        NzCheckboxModule, 
        CommonModule, 
        NzFormModule, 
        NzButtonModule, 
        FormsModule, 
        NzModalModule, 
        NzTableModule, 
        NzInputModule, 
        NzPaginationModule
    ],
    templateUrl: './role.component.html',
    styleUrl: './role.component.css',
})
export class RoleComponent implements OnInit{
    @ViewChild('nzTreeComponent', { static: false }) nzTreeComponent!: NzTreeComponent
    private rightSubscription: Subscription
    private userSubscription: Subscription
    constructor(
        private message: NzMessageService,
        private userStoreService: UserStoreService
    ) {
        this.rightSubscription = this.userStoreService.menuRole$.subscribe((data: any) => {
            const answer = findMenuItem(data, 'Role', 'role')
            this.userRightInside = {
                read: answer?.read ?? false,
                write: answer.write ?? false,
                update: answer.update ?? false,
                delete: answer.delete ?? false
                 // keep default value
            }
        })     
        this.userSubscription = this.userStoreService.user$.subscribe((data: any) => {
            this.superAdmin = data.superAdmin
            this.manager = data.manager
        })
    }
    
    ngOnDestroy() {
        if (this.userStoreService.menuRole$) {
            this.rightSubscription.unsubscribe()
        }
        if (this.userStoreService.user$) {
            this.userSubscription.unsubscribe()
        }
    }
    
    superAdmin: boolean = false
    manager: boolean = false

    userRightInside: any = {
        read: true,
        write: true,
        update: true,
        delete: true
    }

    searchForm: any = {
        page: 1,
        limit: 10
    }

    editForm: RoleForm = {
        id: '',
        code: '',
        name: '',
        remark: '',
        menuIds: [],
        read: false,
        write: false,
        delete: false,
        update: false,
        upload: false
    }

    okText: string = 'Create'

    dataLists: any[] = []
    totals: number = 0
    editFormDialog: boolean = false
    removeDialog: boolean = false
    handleRemoveId: string = ''

    ngOnInit() {
        this.loadSysRoleLists()
        this.loadAllMenuItems()
       
    }

    async submitForm() {
        const url = this.editForm.id === '' ? '/sys/role/create' : `/sys/role/update`

        const res = await postApiWithAuth(url, {
            ...this.editForm,
            ...this.editForm.id ? { _id: this.editForm.id} : {},
        })

        if (res.error) {
            this.message.error(res.error)
        } else if (!res.error) {
            this.editForm = {
                id: '',
                code: '',
                name: '',
                remark: '',
                menuIds: [],
                read: false,
                write: false,
                delete: false,
                update: false,
                upload: false
            }

            this.message.success('Save successful!')
            this.closeDialog()
            this.loadSysRoleLists()

            this.okText = 'Create'
        }
    }

    async loadAllMenuItems() {
        const data = await getApiWithAuth('/sys/menu/all-menu')
        this.menuItems = buildTreeForUI(data)
        console.log(this.menuItems, 'test')
    }

    async loadSysRoleLists() {
        const res = await postApiWithAuth('/sys/role/list', this.searchForm)
        this.dataLists = res.data.lists
        this.totals = res.data.total
    }

    showDialog() {
        this.editFormDialog = true
    }

    closeDialog() {
        this.editFormDialog = false
    }

    handleRomeve(id: string) {
        this.handleRemoveId = id
        this.removeDialog = true
    }

    closeRemoveDialog() {
        this.removeDialog = false
    }

    async handleRemove() {
        const url = `/sys/role/void/${this.handleRemoveId}`

        const res: any = await deleteApiWithAuth(url)

        if (res.error) {
            this.message.error(res.error)
        } else if (!res.error) {
            this.message.success('Delete successful!')
            this.closeRemoveDialog()
            this.loadSysRoleLists()
        }
    }


    dateFormat(data: string) {
        return data ? moment(data).format('DD-MM-YYYY HH:mm') : null
    }

    async getOneData(id:string) {
        const res = await getApiWithAuth(`/sys/role/one/${id}`)
        if (res.error) {
            this.message.error(res.error)
        } else if (!res.error) {
            this.editForm = res.data
            this.okText = 'Update'
            this.showDialog()
        }
    }

    selectedMenusIds: string[] = [];
    defaultMenusIds: any = []
    menusIdsExpandedKeys: any = []

    menuItems: any[] = []
    menuDialog: boolean = false
    handleId: string = ''

    handleMenuItemsIds: any = []



    async openMenuDialog(id: string) {
        this.menuDialog = true
        this.handleId = id

        const url = `/sys/role/one/${id}`

        const res: any = await getApiWithAuth(url)

        this.selectedMenusIds = res.data.menuIds
     //   this.defaultMenusIds = res.menuIds
    }

    closeMenuDialog() {
        this.menuDialog = false
    }

    async handleMeunPermission() {
        const res = await postApiWithAuth('/sys/role/update-permission', {
            id: this.handleId,
            menuIds: this.selectedMenusIds
        })
        if (res.msg) {
            this.message.error(res.message)
        } else if (res.data.MatchedCount === 1 || !res.message) {
            this.handleMenuItemsIds = []
            this.handleId = ''

            this.message.success('Save successful!')
            this.closeMenuDialog()
            this.loadSysRoleLists()
        }
    }


    menuItemClick(event: NzFormatEmitEvent) {
        console.log(event)
    }

    menuItemCheck(event: NzFormatEmitEvent) {
        if (!this.selectedMenusIds) {
            this.selectedMenusIds = [];
        }
        
        if (event.node?.isChecked === false) {
            this.selectedMenusIds = this.selectedMenusIds.filter((item: string) => item !== event.node?.key)
        } else {
            const key = event.node?.key
            if (typeof key === 'string') {
                this.selectedMenusIds.push(key)
            }
        }
    }

    menuItemSelect(keys: string[]): void {
        console.log(keys, this.nzTreeComponent.getSelectedNodeList());
    }

}