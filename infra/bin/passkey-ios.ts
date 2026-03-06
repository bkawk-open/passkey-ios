#!/usr/bin/env node
import 'source-map-support/register';
import * as cdk from 'aws-cdk-lib';
import { PasskeyIosStack } from '../lib/passkey-ios-stack';

const app = new cdk.App();
new PasskeyIosStack(app, 'PasskeyIosStack', {
  env: {
    account: '238576302016',
    region: 'us-east-1',
  },
});
