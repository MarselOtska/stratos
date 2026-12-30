import {test,expect} from '@playwright/test'
test('local operator journey',async({page})=>{
await page.goto(process.env.CONSOLE_URL || 'http://localhost:3180')
await expect(page.getByText('● Connected')).toBeVisible()
await page.getByText('Run sample').click()
await expect(page.locator('tbody tr').first()).toBeVisible()
await page.locator('tbody tr').first().press('Enter')
await expect(page.locator('dialog')).toContainText('Reserved')
await page.keyboard.press('Escape')
for(const n of ['Routing map','Requests','Providers','Cost intelligence','Shadow evaluation','Routing policy','Resilience lab']){
await page.locator('aside').getByText(n,{exact:true}).click()
await expect(page.locator('h1')).toHaveText(n)}
await page.getByRole('button',{name:'Run',exact:true}).first().click()
await expect(page.getByText(/Passed/)).toBeVisible()
await page.setViewportSize({width:390,height:844})
await page.locator('.hamb').click()
await page.getByText('Overview',{exact:true}).click()
expect(await page.evaluate(()=>document.body.scrollWidth)).toBeLessThanOrEqual(390)
})
