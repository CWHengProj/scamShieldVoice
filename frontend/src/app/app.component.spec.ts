import { TestBed, fakeAsync, tick } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { AppComponent } from './app.component';

describe('AppComponent', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [AppComponent],
      providers: [provideHttpClient(), provideHttpClientTesting()]
    }).compileComponents();
  });

  it('should create the two-pane WhatsApp family chat app', () => {
    const fixture = TestBed.createComponent(AppComponent);
    const app = fixture.componentInstance;
    expect(app).toBeTruthy();
  });

  it('should render separate selector pane and chat pane with 6 personas', () => {
    const fixture = TestBed.createComponent(AppComponent);
    fixture.detectChanges();
    const compiled = fixture.nativeElement as HTMLElement;
    expect(compiled.querySelector('.selector-pane')).toBeTruthy();
    expect(compiled.querySelector('.chat-pane')).toBeTruthy();
    expect(compiled.querySelector('.group-title')?.textContent).toContain('Ah Gong & Ah Ma Family');
    expect(compiled.querySelectorAll('.persona-card').length).toBe(6);
    expect(compiled.querySelector('.quick-reply-bar')).toBeNull();
    expect(compiled.querySelector('.wa-send-btn svg.wa-send-icon')).toBeTruthy();
    expect(compiled.querySelector('.wa-mic-btn')).toBeNull();
  });

  it('should show typing indicator and auto-reply within 3 seconds when sending a voice note', fakeAsync(() => {
    const fixture = TestBed.createComponent(AppComponent);
    const app = fixture.componentInstance;
    fixture.detectChanges();

    // Populate a bulletin directly so test does not wait for HTTP fallback.
    app.selectedBulletin = {
      id: 1,
      source_guid: 'test-1',
      title: 'Job Scam Alert',
      scam_type: 'Job Scam',
      summary: 'Watch out for task scams.',
      safety_tips: [],
      source_url: 'https://www.scamshield.gov.sg/resources/scam-bulletins/',
      poster_url: '',
      published_at: '2026-11-20T00:00:00Z',
      audio_clips: [
        {
          id: 1,
          bulletin_id: 1,
          persona: 'chinese_uncle',
          tone: 'urgent',
          script: 'Eh, did you hear? Careful of job scams!',
          object_key: 'test.wav',
          mime_type: 'audio/wav',
          audio_source: 'gemini-live',
          duration_sec: 8
        }
      ]
    };

    const beforeCount = app.messages.length;
    app.sendSelectedBulletinToChat();
    expect(app.messages.length).toBe(beforeCount + 1);

    tick(300);
    expect(app.typingMember).toBeTruthy();

    tick(2800);
    expect(app.typingMember).toBeNull();
    expect(app.messages.length).toBeGreaterThan(beforeCount + 1);
    const lastText = app.messages[app.messages.length - 1].text ?? '';
    expect(lastText).not.toContain('(Job Scam)');
  }));
});
