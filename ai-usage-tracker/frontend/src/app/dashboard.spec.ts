import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { it, expect } from 'vitest';
import { AppComponent } from './app.component';

it('troca o ID e separa eventos mensais do histórico, inclusive em mês vazio', async () => {
  TestBed.configureTestingModule({ imports:[AppComponent], providers:[provideHttpClient(),provideHttpClientTesting()] });
  const http = TestBed.inject(HttpTestingController);
  const fixture = TestBed.createComponent(AppComponent);
  const root: HTMLElement = fixture.nativeElement;
  fixture.componentInstance.month = '2026-12';
  fixture.detectChanges();
  http.expectOne('/api/developers').flush({items:['dev-123','dev-456']});
  const row = {tool:'devin', quantity:1, cost_usd:2, timestamp:'2026-12-01T10:30:00Z', event_id:'id-completo'};
  const older = {...row, timestamp:'2026-11-01T10:30:00Z'};
  async function reply(id:string, empty:boolean) {
    const zero = {events:0, quantity:0, cost_usd:0};
    const month = empty ? '2026-10' : '2026-12';
    http.expectOne('/api/developers/'+id+'/summary?month='+month+'&include=events').flush({
      developer_id:id, month, total_events:empty?0:1, total_cost_usd:empty?0:2, last_activity:empty?null:row.timestamp,
      by_tool:{devin:empty?zero:{events:1,quantity:1,cost_usd:2},bedrock:zero,copilot:zero},items:empty?[]:[row]
    });
    http.expectOne('/api/developers/'+id+'/events?limit=20').flush({items:[row,older]});
    fixture.detectChanges();
    await fixture.whenStable();
  }
  await reply('dev-123',false);
  const select = root.querySelector('select')!;
  select.value = 'dev-456';
  select.dispatchEvent(new Event('change'));
  await reply('dev-456',false);
  expect(root.querySelector('.section-title')?.textContent).toContain('dev-456');
  expect(root.querySelectorAll('details')).toHaveLength(1);
  root.querySelector('summary')!.click();
  expect(root.querySelector('details[open] code')?.textContent).toBe(row.event_id);
  root.querySelectorAll('button')[3].click();
  fixture.detectChanges();
  expect(root.querySelectorAll('details')).toHaveLength(2);
  const input = root.querySelector<HTMLInputElement>('#month')!;
  input.value = '2026-10';
  input.dispatchEvent(new Event('input'));
  await reply('dev-456',true);
  expect(root.textContent).toContain('Nenhum evento neste mês');
  expect(root.querySelectorAll('details')).toHaveLength(2);
  http.verify();
});
