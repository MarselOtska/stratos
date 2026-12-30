import {chromium} from '@playwright/test'
const browser=await chromium.launch()
const context=await browser.newContext({viewport:{width:1440,height:940},recordVideo:{dir:'/tmp/stratos-video',size:{width:1440,height:940}}})
const page=await context.newPage()
await page.goto('http://localhost:3180')
await page.getByText('Run sample').click()
await page.waitForTimeout(1700)
await page.screenshot({path:'../../docs/overview.png'})
for(const p of ['Routing map','Shadow evaluation','Resilience lab']){
await page.locator('aside').getByText(p,{exact:true}).click()
await page.waitForTimeout(1500)}
for(const b of await page.getByRole('button',{name:'Run',exact:true}).all()){await b.click();await page.waitForTimeout(350)}
await page.waitForTimeout(1600)
await context.close()
await page.video().saveAs('../../docs/demo.webm')
await browser.close()
