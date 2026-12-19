export default {
    name: 'AppLoginWithCode',
    props: {
        connected: {
            type: Array,
            default: null,
        }
    },
    watch: {
        connected: function(val) {
            if (val) {
                this.resetPairing();
                $('#modalLoginWithCode').modal('hide');
            }
        },
    },
    data: () => {
        return {
            phone: '',
            submitting: false,
            pair_code: null,
            pairStatus: '',
            session: null,
            timer: null,
            controller: null,
        };
    },
    methods: {
        async openModal() {
            try {
                if (this.connected) throw Error('You are already logged in.');

                $('#modalLoginWithCode').modal({
                    onHide: () => this.resetPairing(),
                    onApprove: function() {
                        return false;
                    },
                }).modal('show');
            } catch (err) {
                showErrorInfo(err);
            }
        },
        resetPairing() {
            clearTimeout(this.timer);
            this.timer = null;
            this.controller?.abort();
            this.controller = null;
            this.session = null;
            this.pair_code = null;
            this.pairStatus = '';
            this.submitting = false;
            this.phone = '';
        },
        displayCode(result) {
            this.pairStatus = result.status || 'ready';
            this.pair_code = this.pairStatus === 'ready' ? result.pair_code : null;
            if (this.session && ['ready', 'refreshing'].includes(this.pairStatus)) {
                this.timer = setTimeout(() => this.pollCode(), 2000);
            } else {
                this.session = null;
            }
        },
        async pollCode() {
            clearTimeout(this.timer);
            this.timer = null;
            if (!this.session) return;
            const {signal} = this.controller;
            try {
                const {data} = await window.http.get('/app/login-with-code/status', {
                    signal, timeout: 10000, headers: {'X-Pair-Session': this.session},
                });
                if (!signal.aborted) this.displayCode(data.results);
            } catch (err) {
                if (!signal.aborted) this.displayCode({status: err.response?.status === 404 ? 'expired' : 'failed'});
            }
        },
        async handleSubmit() {
            if (this.submitting || !this.phone.trim()) return;
            const phone = this.phone.trim();
            this.resetPairing();
            this.phone = phone;
            this.controller = new AbortController();
            const {signal} = this.controller;
            try {
                this.submitting = true;
                const {data} = await window.http.get('/app/login-with-code', {params: {phone}, signal});
                if (signal.aborted) return;
                this.session = data.results.pair_session_id;
                this.displayCode(data.results);
            } catch (err) {
                if (!signal.aborted) showErrorInfo(err.response?.data?.message || err.message);
            } finally {
                if (!signal.aborted) this.submitting = false;
            }
        },
    },
    beforeUnmount() {
        this.resetPairing();
    },
    template: `
    <div class="green card" @click="openModal" style="cursor: pointer">
        <div class="content">
            <a class="ui teal right ribbon label">App</a>
            <div class="header">Login with Code</div>
            <div class="description">
                Enter your pairing code to log in and access your devices.
            </div>
        </div>
    </div>
    
    <!--  Modal Login  -->
    <div class="ui small modal" id="modalLoginWithCode">
        <i class="close icon"></i>
        <div class="header">
            Link with a phone number
        </div>
        <div class="content">
            <div class="ui message info">
                <div class="header">How to pair?</div>
                <ol>
                    <li>Open Linked devices in WhatsApp and tap Link a device.</li>
                    <li>Choose Link with phone number instead and enter the code shown here.</li>
                </ol>
            </div>
            
            <div class="ui form">
                <div class="field">
                    <label for="pair-phone">Phone number with country code</label>
                    <div class="ui action input">
                        <input id="pair-phone" type="tel" v-model="phone" placeholder="Phone number"
                            @keyup.enter="handleSubmit" :disabled="submitting || !!session">
                        <button type="button" class="ui positive button" :class="{loading: submitting}"
                            :disabled="submitting || !!session || !phone.trim()" @click="handleSubmit">
                            {{ pairStatus ? 'Get new code' : 'Get code' }}
                        </button>
                    </div>
                </div>
            </div>
            <div aria-live="polite">
                <div class="ui center aligned segment" v-if="pair_code">
                    <div class="header">Pairing code</div>
                    <strong style="font-size: 32px; letter-spacing: .08em">{{ pair_code }}</strong>
                </div>
                <p v-else-if="pairStatus === 'refreshing'">Getting a replacement code…</p>
                <p v-else-if="pairStatus === 'manual_refresh'">WhatsApp needs you to request a new code.</p>
                <p v-else-if="pairStatus === 'expired'">This code expired. Request a new code.</p>
                <p v-else-if="pairStatus === 'failed'">Pairing stopped. Request a new code to try again.</p>
                <p v-else-if="pairStatus === 'paired'">Device linked.</p>
            </div>
        </div>
    </div>
    `,
};
