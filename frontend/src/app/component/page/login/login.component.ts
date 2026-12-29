import { Component, OnInit } from '@angular/core'
import { CommonModule } from '@angular/common'
import { Router } from '@angular/router'
import { FormsModule } from '@angular/forms'
import { UserStoreService } from '../../../../state/user.service'
import { postApi, getApiFromOutside } from '../../../../tool/httpRequest-public'
import { NzMessageService } from 'ng-zorro-antd/message'

@Component({
    // selector: 'app-footer',
    standalone: true,
    imports: [CommonModule, FormsModule],
    templateUrl: './login.component.html',
    styleUrl: './login.component.scss',
})
export class LoginComponent implements OnInit{
    constructor(
        private userStoreService: UserStoreService, 
        private router: Router,
        private message: NzMessageService
    ) {}
    ngOnInit(): void {
        this.getIpAdress()
    }

    loginForm: any = {
        username: '',
        password: '',
        ipAddress: ''
    }

    standalone = {
        standalone: true
    }

    async login() {

        const res = await postApi('/auth/login', this.loginForm)

        if (res?.accessToken) {
            this.userStoreService.setAccessToken(res.accessToken)
            const checkpoint = await this.userStoreService.isAuthenticated()
            if (checkpoint) {
                /* this.userStoreService.user$.subscribe((data: any) => {
                    if (data) {
                        this.router.navigate(['/tasks'])
                    }   
                }) */
                this.router.navigate(['/tasks'])
            }
        } else if (!res.accessToken) {
            this.message.error(res.message)
        }
    }

    cleanForm() {
        this.loginForm = {
            username: '',
            password: '',
            ipAddress: ''
        }
    }

    async getIpAdress() {
        const res = await getApiFromOutside('https://geolocation-db.com/json/')
        this.loginForm.ipAddress = res.IPv4
    }
}