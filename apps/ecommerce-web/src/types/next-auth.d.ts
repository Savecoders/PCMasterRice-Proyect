import 'next-auth';
import type { Subject } from '../lib/contracts';
declare module 'next-auth' { interface Session { subject?: Subject } }
