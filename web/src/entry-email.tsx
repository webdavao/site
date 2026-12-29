import { defineEmails } from '@nedpals/pbssr/email';
import { NewsletterIssueEmail } from './emails/NewsletterIssueEmail';
import { SubmissionAlertEmail } from './emails/SubmissionAlertEmail';
import { WelcomeEmail } from './emails/WelcomeEmail';

export default defineEmails({
  issue: NewsletterIssueEmail,
  welcome: WelcomeEmail,
  submissionAlert: SubmissionAlertEmail,
});
