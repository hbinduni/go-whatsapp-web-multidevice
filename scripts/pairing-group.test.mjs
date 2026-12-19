import {test} from 'node:test';
import assert from 'node:assert/strict';
import Login from '../src/views/components/AppLoginWithCode.js';
import Group from '../src/views/components/GroupCreate.js';

function mount(t, component, http) {
    globalThis.window = {http};
    t.after(() => { delete globalThis.window; });
    const vm = {...component.data(), ...component.methods};
    t.after(() => component.beforeUnmount?.call(vm));
    return vm;
}

test('group creation submits the selected history policy and resets to all members', async t => {
    const requests = [];
    const form = mount(t, Group, {
        post: async (url, body) => { requests.push({url,body}); return {data:{message:'ok'}}; },
    });
    assert.match(Group.template, /v-model="historyMode"/);
    assert.equal(form.historyMode, 'all_member_share');
    form.historyMode = 'admin_share';
    form.title = 'Team';
    form.participants = ['', {jid:'123'}];
    await form.submitApi();
    assert.deepEqual(requests, [{url:'/group',body:{
        title:'Team', participants:['123'], member_share_group_history_mode:'admin_share',
    }}]);
    assert.equal(form.historyMode,'all_member_share');
});

test('status polling replaces the code without another phone request, then stops for manual refresh', async t => {
    const requests = [];
    const responses = [
        {pair_code:'AAAA-BBBB',pair_session_id:'session',status:'ready'},
        {status:'refreshing'},
        {status:'ready',pair_code:'CCCC-DDDD'},
        {status:'manual_refresh'},
    ];
    const form = mount(t, Login, {
        get: async (url,opts) => {requests.push({url,opts});return {data:{results:responses.shift()}};},
    });
    form.phone='123456789';
    await form.handleSubmit();
    assert.equal(form.pair_code,'AAAA-BBBB');
    await form.pollCode();
    assert.equal(form.pair_code,null);
    await form.pollCode();
    assert.equal(form.pair_code,'CCCC-DDDD');
    await form.pollCode();
    assert.equal(form.pair_code,null);
    assert.equal(form.pairStatus,'manual_refresh');
    assert.equal(form.timer,null);
    assert.equal(requests.length,4);
    for (const {url,opts} of requests.slice(1)) {
        assert.equal(url,'/app/login-with-code/status');
        assert.equal(opts.headers['X-Pair-Session'],'session');
        assert.equal(opts.params,undefined);
    }
});

test('a late response cannot restore a code after the dialog closes', async t => {
    let complete;
    const form = mount(t, Login, {get: () => new Promise(resolve => {complete=resolve;})});
    form.phone='123456789';
    const pending=form.handleSubmit();
    form.resetPairing();
    complete({data:{results:{pair_code:'OLD-CODE',pair_session_id:'old'}}});
    await pending;
    assert.equal(form.timer,null);
    assert.equal(form.pair_code,null);
    assert.equal(form.phone,'');
});

test('legacy servers return a usable code without activating polling', async t => {
    const form = mount(t, Login, {get: async () => ({data:{results:{pair_code:'AAAA-BBBB'}}})});
    form.phone='123456789';
    await form.handleSubmit();
    assert.equal(form.pair_code,'AAAA-BBBB');
    assert.equal(form.timer,null);
});
