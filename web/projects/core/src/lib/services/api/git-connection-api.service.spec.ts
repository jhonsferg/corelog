import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';

import { provideCorelogTesting } from '../../../testing';
import { GitConnectionApiService } from './git-connection-api.service';

function setup(): HttpTestingController {
  TestBed.configureTestingModule({
    providers: [provideCorelogTesting(), provideHttpClient(), provideHttpClientTesting()],
  });
  return TestBed.inject(HttpTestingController);
}

describe('GitConnectionApiService', () => {
  afterEach(() => TestBed.resetTestingModule());

  it('lists the connections of a project without any secret', () => {
    const http = setup();
    let names: string[] = [];
    TestBed.inject(GitConnectionApiService)
      .list('p-1')
      .subscribe((connections) => (names = connections.map((c) => c.name)));
    http.expectOne('/api/v1/projects/p-1/git/connections').flush({
      data: [
        {
          id: 'c1',
          project_id: 'p-1',
          provider: 'github',
          name: 'Backend',
          created_by: null,
          created_at: '2026-01-01T00:00:00Z',
        },
      ],
    });
    expect(names).toEqual(['Backend']);
  });

  it('creates a connection and returns the webhook URL and the secret', () => {
    const http = setup();
    let created: { webhookUrl: string; secret: string; provider: string } | undefined;
    TestBed.inject(GitConnectionApiService)
      .create('p-1', { provider: 'gitlab', name: 'Web' })
      .subscribe((value) => {
        created = {
          webhookUrl: value.webhookUrl,
          secret: value.secret,
          provider: value.connection.provider,
        };
      });
    const request = http.expectOne({
      method: 'POST',
      url: '/api/v1/projects/p-1/git/connections',
    });
    expect(request.request.body).toEqual({ provider: 'gitlab', name: 'Web' });
    request.flush({
      data: {
        id: 'c2',
        project_id: 'p-1',
        provider: 'gitlab',
        name: 'Web',
        created_at: '2026-01-01T00:00:00Z',
        webhook_url: 'https://corelog.example/api/v1/git/connections/c2/webhook',
        secret: 'a1b2c3',
      },
    });
    expect(created).toEqual({
      webhookUrl: 'https://corelog.example/api/v1/git/connections/c2/webhook',
      secret: 'a1b2c3',
      provider: 'gitlab',
    });
  });

  it('deletes a connection by id', () => {
    const http = setup();
    TestBed.inject(GitConnectionApiService).remove('p-1', 'c2').subscribe();
    http
      .expectOne({ method: 'DELETE', url: '/api/v1/projects/p-1/git/connections/c2' })
      .flush(null);
  });
});
