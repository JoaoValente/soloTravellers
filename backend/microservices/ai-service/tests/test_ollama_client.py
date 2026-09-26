import json
import os
import sys
import unittest
from unittest import mock

sys.path.insert(0, os.path.join(os.path.dirname(__file__), '..', 'app'))

try:
    import requests  # noqa: F401
except ImportError:  # dependencies are only guaranteed inside the service image
    requests = None

VALID_REPLY = json.dumps({'days': [{'theme': 'Arrival', 'activities': [{'name': 'Walk', 'cost': 5}]}]})


@unittest.skipIf(requests is None, 'requests is not installed')
class OllamaClientTest(unittest.TestCase):
    def make_client(self, reachable=False):
        import ollama_client
        response = mock.Mock(status_code=200)
        get = mock.Mock(return_value=response) if reachable else mock.Mock(side_effect=OSError('down'))
        with mock.patch.object(ollama_client.requests, 'get', get):
            return ollama_client.OllamaClient('http://ollama.test')

    def test_fallback_chat_answers_instead_of_crashing(self):
        # Regression: the keyword table used lists as dict keys, raising TypeError.
        client = self.make_client(reachable=False)
        self.assertIn('accommodations', client.generate_travel_response('I need a hotel in Rome'))
        self.assertIn('AI travel assistant', client.generate_travel_response('zzz'))

    def test_first_access_checks_immediately(self):
        client = self.make_client(reachable=True)
        self.assertTrue(client.enabled)

    def test_recovers_when_ollama_starts_later(self):
        import ollama_client
        client = self.make_client(reachable=False)
        self.assertFalse(client.enabled)

        client._last_check = None  # let the throttle expire
        with mock.patch.object(ollama_client.requests, 'get', return_value=mock.Mock(status_code=200)):
            self.assertTrue(client.enabled)

    def test_plan_retries_once_on_unusable_reply(self):
        client = self.make_client(reachable=True)
        with mock.patch.object(client, '_generate_completion', side_effect=['not json', VALID_REPLY]) as gen:
            plan = client.plan_itinerary('Paris', 1, 500.0, 'USD', [], 'cultural', None)
        self.assertEqual(gen.call_count, 2)
        self.assertEqual(plan['currency'], 'USD')
        self.assertEqual(plan['itinerary'][0]['activities'][0]['name'], 'Walk')
        self.assertTrue(gen.call_args.kwargs['json_mode'])

    def test_plan_gives_up_after_two_bad_replies(self):
        client = self.make_client(reachable=True)
        with mock.patch.object(client, '_generate_completion', return_value=None) as gen:
            self.assertIsNone(client.plan_itinerary('Paris', 1, 500.0, 'USD', [], '', None))
        self.assertEqual(gen.call_count, 2)


if __name__ == '__main__':
    unittest.main()
